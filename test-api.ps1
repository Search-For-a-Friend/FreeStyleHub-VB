$ErrorActionPreference = "Stop"

$uri = "http://localhost:8080/merge"
$file1Path = "ressources\files\placeholder_instrumental.mp3"
$file2Path = "ressources\files\placeholder_voice.wav"

# Check if files exist
if (-not (Test-Path $file1Path)) {
    Write-Error "File not found: $file1Path"
    exit 1
}
if (-not (Test-Path $file2Path)) {
    Write-Error "File not found: $file2Path"
    exit 1
}

Write-Host "Testing Audio Merge API..."
Write-Host "File 1: $file1Path"
Write-Host "File 2: $file2Path"

# Use .NET WebClient for multipart upload
$webClient = New-Object System.Net.WebClient

# Create boundary
$boundary = [System.Guid]::NewGuid().ToString()
$webClient.Headers.Add("Content-Type", "multipart/form-data; boundary=$boundary")

# Build multipart body
$file1Bytes = [System.IO.File]::ReadAllBytes((Resolve-Path $file1Path))
$file2Bytes = [System.IO.File]::ReadAllBytes((Resolve-Path $file2Path))

$encoding = [System.Text.Encoding]::UTF8
$body = New-Object System.IO.MemoryStream

# Helper function to write string to stream
function Write-StringToStream($stream, $str) {
    $bytes = $encoding.GetBytes($str)
    $stream.Write($bytes, 0, $bytes.Length)
}

# Write file1
Write-StringToStream $body "--$boundary`r`n"
Write-StringToStream $body "Content-Disposition: form-data; name=`"file1`"; filename=`"placeholder_instrumental.mp3`"`r`n"
Write-StringToStream $body "Content-Type: audio/mpeg`r`n`r`n"
$body.Write($file1Bytes, 0, $file1Bytes.Length)
Write-StringToStream $body "`r`n"

# Write file2
Write-StringToStream $body "--$boundary`r`n"
Write-StringToStream $body "Content-Disposition: form-data; name=`"file2`"; filename=`"placeholder_voice.wav`"`r`n"
Write-StringToStream $body "Content-Type: audio/wav`r`n`r`n"
$body.Write($file2Bytes, 0, $file2Bytes.Length)
Write-StringToStream $body "`r`n"

# Write format
Write-StringToStream $body "--$boundary`r`n"
Write-StringToStream $body "Content-Disposition: form-data; name=`"format`"`r`n`r`n"
Write-StringToStream $body "mp3`r`n"

# Write mode
Write-StringToStream $body "--$boundary`r`n"
Write-StringToStream $body "Content-Disposition: form-data; name=`"mode`"`r`n`r`n"
Write-StringToStream $body "mix`r`n"

# Write duration
Write-StringToStream $body "--$boundary`r`n"
Write-StringToStream $body "Content-Disposition: form-data; name=`"duration`"`r`n`r`n"
Write-StringToStream $body "longest`r`n"

# End boundary
Write-StringToStream $body "--$boundary--`r`n"

$body.Position = 0
$bodyBytes = $body.ToArray()

Write-Host "Uploading files..."
$response = $webClient.UploadData($uri, "POST", $bodyBytes)
$responseString = [System.Text.Encoding]::UTF8.GetString($response)

Write-Host "Response:"
Write-Host $responseString

# Parse response to get job_id
if ($responseString -match '"job_id"\s*:\s*"([^"]+)"') {
    $jobId = $matches[1]
    Write-Host "`nJob ID: $jobId"
    
    if ($responseString -match '"output_url"\s*:\s*"([^"]+)"') {
        $outputUrl = $matches[1]
        Write-Host "Output URL: $outputUrl"
        
        # Download the result
        $downloadUrl = "http://localhost:8080$outputUrl"
        Write-Host "`nDownloading merged file from: $downloadUrl"
        
        $outputFile = "merged_output.mp3"
        $webClient.DownloadFile($downloadUrl, $outputFile)
        Write-Host "Downloaded to: $outputFile"
    }
} else {
    Write-Host "Failed to parse response"
}
