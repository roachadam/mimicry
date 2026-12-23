package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/roachadam/mimicry/internal/harness/internal/browser"
	"github.com/roachadam/mimicry/internal/harness/internal/capture"
	"github.com/roachadam/mimicry/internal/harness/internal/clientcert"
)

// autoSelectKeys are Chrome's and Edge's AutoSelectCertificateForUrls
// policy keys of the current user: a string value per entry, named 1, 2,
// and so on.
var autoSelectKeys = map[string]string{
	"chrome": `HKCU:\Software\Policies\Google\Chrome\AutoSelectCertificateForUrls`,
	"edge":   `HKCU:\Software\Policies\Microsoft\Edge\AutoSelectCertificateForUrls`,
	"brave":  `HKCU:\Software\Policies\BraveSoftware\Brave\AutoSelectCertificateForUrls`,
}

// clientCertRefusal says why b cannot take a client-certificate scenario
// here, "" when it can: every browser here reads the user's store.
func clientCertRefusal(*browser.Browser) string {
	return ""
}

// installClientCert imports the identity in the PKCS#12 file p12 into the
// user's store (Cert:\CurrentUser\My, its CA among the user's intermediate
// CAs), where the Chromium browsers read identities, and Firefox through its
// osclientcerts module (browser.Target.ClientCert); for the Chromium browsers it
// adds AutoSelectCertificateForUrls entries for hosts to the user's
// policies after any there.
func installClientCert(ctx context.Context, b *browser.Browser, p12 string, hosts []string) (func(context.Context) error, error) {
	// The passphrase goes in a file beside p12, never in the script, which
	// an error message could show. addedPath records the thumbprints this
	// import added even if it fails part way, so cleanup stays scoped.
	pass := p12 + ".passphrase"
	if err := os.WriteFile(pass, []byte(clientcert.Password), 0o600); err != nil {
		return nil, err
	}

	defer func() {
		_ = os.Remove(pass)
	}()

	addedPath := p12 + ".added"

	defer func() {
		_ = os.Remove(addedPath)
	}()

	script := `$stores = @('Cert:\CurrentUser\My', 'Cert:\CurrentUser\CA')
$ca = ` + browser.PSQuote("CN="+clientcert.CACommonName) + `
$before = @($stores | ForEach-Object { Get-ChildItem $_ -ErrorAction SilentlyContinue } | Where-Object { $_.Issuer -eq $ca -or $_.Subject -eq $ca } | ForEach-Object { $_.Thumbprint })
$p = ConvertTo-SecureString -String (Get-Content -Raw -LiteralPath ` + browser.PSQuote(pass) + `) -AsPlainText -Force
$importErr = ''
try { Import-PfxCertificate -FilePath ` + browser.PSQuote(p12) + ` -CertStoreLocation Cert:\CurrentUser\My -Password $p | Out-Null }
catch { $importErr = $_.Exception.Message }
$added = @($stores | ForEach-Object { Get-ChildItem $_ -ErrorAction SilentlyContinue } | Where-Object { $_.Issuer -eq $ca -or $_.Subject -eq $ca } | ForEach-Object { $_.Thumbprint } | Where-Object { $before -notcontains $_ })
Set-Content -LiteralPath ` + browser.PSQuote(addedPath) + ` -Value ($added -join ',') -Encoding ASCII
if ($importErr) { [Console]::Out.WriteLine("IMPORT-ERROR: " + $importErr); exit 0 }
`

	if key, ok := autoSelectKeys[b.Name]; ok && capture.Chromium(b.Name) {
		quoted := make([]string, len(hosts))
		for i, e := range clientcert.AutoSelectEntries(hosts) {
			quoted[i] = browser.PSQuote(e)
		}

		script += `$k = ` + browser.PSQuote(key) + `
if (-not (Test-Path $k)) { New-Item -Path $k -Force | Out-Null }
$names = @((Get-Item $k).GetValueNames())
foreach ($e in @(` + strings.Join(quoted, ", ") + `)) {
	$n = 1
	while ($names -contains "$n") { $n++ }
	New-ItemProperty -Path $k -Name "$n" -Value $e -PropertyType String | Out-Null
	$names += "$n"
}
`
	}

	out, err := browser.PowerShell(ctx, script)

	added, _ := os.ReadFile(addedPath)
	thumbs := strings.FieldsFunc(string(added), func(r rune) bool {
		return r == ',' || r == '\n' || r == '\r' || r == ' '
	})

	cleanup := func(ctx context.Context) error {
		return removeClientCertsFor(ctx, thumbs)
	}

	if err != nil {
		return nil, errors.Join(fmt.Errorf("importing the client identity: %w", err), cleanup(context.WithoutCancel(ctx)))
	}

	if msg, ok := strings.CutPrefix(strings.TrimSpace(out), "IMPORT-ERROR: "); ok {
		return nil, errors.Join(fmt.Errorf("importing the client identity: %s", msg), cleanup(context.WithoutCancel(ctx)))
	}

	return cleanup, nil
}

// removeClientCerts removes every identity a run's client CA issued, and
// the CA, from the user's store, and the policy entries naming it (with
// keys left empty by that); the user's own entries stay. It is for
// -cleanup, which runs in a new process and knows only the CA's name.
func removeClientCerts(ctx context.Context) error {
	ca := browser.PSQuote("CN=" + clientcert.CACommonName)

	return removeClientCertsScript(ctx, `Get-ChildItem Cert:\CurrentUser\My, Cert:\CurrentUser\CA | Where-Object { $_.Issuer -eq `+ca+` } | ForEach-Object {
	if ($_.HasPrivateKey) { Remove-Item -Path $_.PSPath -DeleteKey } else { Remove-Item -Path $_.PSPath }
}
`)
}

// removeClientCertsFor removes only the identities in thumbs that this
// process imported (and the policy entries naming its CA): a capture run
// leaves anything another process installed.
func removeClientCertsFor(ctx context.Context, thumbs []string) error {
	if len(thumbs) == 0 {
		return removePolicyEntries(ctx)
	}

	quoted := make([]string, len(thumbs))
	for i, t := range thumbs {
		quoted[i] = browser.PSQuote(t)
	}

	return removeClientCertsScript(ctx, `$thumbs = @(`+strings.Join(quoted, ", ")+`)
foreach ($t in $thumbs) {
	foreach ($store in @('Cert:\CurrentUser\My', 'Cert:\CurrentUser\CA')) {
		$c = Get-Item -Path (Join-Path $store $t) -ErrorAction SilentlyContinue
		if ($c) {
			if ($c.HasPrivateKey) { Remove-Item -Path $c.PSPath -DeleteKey } else { Remove-Item -Path $c.PSPath }
		}
	}
}
`)
}

// removeClientCertsScript removes the identities in certScript and then
// the AutoSelect policy entries naming this run's client CA.
func removeClientCertsScript(ctx context.Context, certScript string) error {
	keys := make([]string, 0, len(autoSelectKeys))
	for _, k := range autoSelectKeys {
		keys = append(keys, browser.PSQuote(k))
	}

	name := browser.PSQuote("*" + clientcert.CACommonName + "*")

	_, err := browser.PowerShell(ctx, certScript+`foreach ($k in @(`+strings.Join(keys, ", ")+`)) {
	if (-not (Test-Path $k)) { continue }
	$i = Get-Item $k
	foreach ($n in $i.GetValueNames()) {
		if ($i.GetValue($n) -like `+name+`) { Remove-ItemProperty -Path $k -Name $n }
	}
	# Remove the keys left empty, up to the policies' root.
	while ($k -notlike 'HKCU:\Software\Policies' -and (Test-Path $k)) {
		$i = Get-Item $k
		if ($i.ValueCount -gt 0 -or $i.SubKeyCount -gt 0) { break }
		Remove-Item -Path $k
		$k = Split-Path $k -Parent
	}
}`)
	if err != nil {
		return fmt.Errorf("removing the client identities and their policy entries: %w", err)
	}

	return nil
}

// removePolicyEntries removes only the AutoSelect policy entries naming
// this run's client CA, leaving certificate stores alone.
func removePolicyEntries(ctx context.Context) error {
	return removeClientCertsScript(ctx, "")
}
