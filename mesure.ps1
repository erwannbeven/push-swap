foreach ($n in 100, 500) {
    $c = @()
    for ($i = 0; $i -lt 10; $i++) {
        $a = (1..$n | Get-Random -Count $n) -join " "
        $ins = & .\push-swap.exe $a
        if (($ins | & .\checker.exe $a) -ne "OK") { Write-Host "ERREUR n=$n" }
        $c += @($ins).Count
    }
    $s = $c | Measure-Object -Minimum -Average -Maximum
    Write-Host "n=$n : min=$($s.Minimum) moyenne=$([math]::Round($s.Average)) max=$($s.Maximum)"
}