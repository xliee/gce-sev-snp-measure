# Firmware Measurement Calculator

A CLI tool to calculate SEV-SNP measurements from firmware files for Google Cloud Confidential VMs Hypervisor.

This tool is built around the [gce-tcb-verifier](https://github.com/google/gce-tcb-verifier) library, which implements this functionality but does not expose a CLI tool for using it directly.

## Build

```bash
git clone https://github.com/xliee/gce-sev-snp-measure
cd gce-sev-snp-measure
go build -o measure .
```

## Usage

```bash
# Calculate SEV-SNP measurement
./measure --firmware=/path/to/firmware.fd --vcpus=1 --product=milan

```

## Options

- `--firmware`: Path to firmware file (.fd) - **Required**
- `--vcpus`: Number of vCPUs at launch (default: 1)
- `--product`: SEV-SNP product type: `milan` or `genoa` (default: milan)

## Examples

### SEV-SNP with 1 vCPU on Milan
```bash
./measure --firmware=OVMF.fd --vcpus=1 --product=milan
```

### SEV-SNP with 4 vCPUs on Genoa
```bash
./measure --firmware=OVMF.fd --vcpus=4 --product=genoa
```

### SEV-SNP with 2 vCPUs on Milan (n2d-standard-2)
```bash
./measure --firmware=./OVMF.fd --vcpus=2 --product=milan
```

Output:
```
Firmware file: ./OVMF.fd
Firmware size: 2097152 bytes (2.00 MB)
=== SEV-SNP Measurement ===
Product: milan
vCPUs: 2
Measurement (hex): 14195fde36852b69f2ac17166ebf3223351b1c34814f110339412652819073e061ed7c47e6e00d02a817aeb4992ce20d
Measurement (bytes): 48 bytes
```

## Getting the firmware images

### Prerequisites: Get Attestation Report

Both options require retrieving an attestation report from your Confidential VM. Choose one of these tools:

**[snpguest](https://github.com/virtee/snpguest)** (Easiest):
```bash
# Generate attestation report
snpguest report ./report.bin ./request-file.txt --random

# View measurement (needed for manual option)
snpguest display report ./report.bin
```

Alternatives:
- [go-tpm-tools](https://github.com/google/go-tpm-tools) (AMD SEV-SNP or Intel TDX)
- [go-sev-guest](https://github.com/google/go-sev-guest) (AMD SEV-SNP)

### Option 1: Using gcetcbendorsement (Recommended)

1. Extract the launch endorsement from your attestation report:
   ```bash
   gcetcbendorsement extract report.bin -o endorsement.binarypb
   ```

2. Extract the firmware digest from the endorsement:
   ```bash
   gcetcbendorsement inspect endorsement.binarypb --path=digest
   ```

3. Download the firmware binary using the digest:
   ```bash
   gsutil cp gs://gce_tcb_integrity/ovmf_x64_csm/<DIGEST>.fd ./OVMF.fd
   ```

### Option 2: Manual Extraction

1. Extract the 384-bit measurement at offset `90h` from the attestation report (or use `snpguest display report`)
2. Download the endorsement from Cloud Storage:
   ```bash
   gsutil cp gs://gce_tcb_integrity/ovmf_x64_csm/sevsnp/<384_BIT_MEASUREMENT>.binarypb endorsement.binarypb
   ```
3. Decode the endorsement using protobuf with [`VMLaunchEndorsement`](https://docs.cloud.google.com/confidential-computing/confidential-vm/docs/verify-firmware#uefi_golden_measurements) message definition
4. Extract the `digest` field from `VMGoldenMeasurement`
5. Download the firmware binary:
   ```bash
   gsutil cp gs://gce_tcb_integrity/ovmf_x64_csm/<DIGEST>.fd ./OVMF.fd
   ```

### Example: n2d-standard-2 (2 vCPUs)

From an n2d-standard-2 Confidential VM, the attestation report measurement was:
```
14195fde36852b69f2ac17166ebf3223351b1c34814f110339412652819073e061ed7c47e6e00d02a817aeb4992ce20d
```
Endorsement URL:
```
gs://gce_tcb_integrity/ovmf_x64_csm/sevsnp/14195fde36852b69f2ac17166ebf3223351b1c34814f110339412652819073e061ed7c47e6e00d02a817aeb4992ce20d.binarypb
```

After downloading and decoding the endorsement (verifying signature against [GCE-cc-tcb-root](https://pki.goog/cloud_integrity/GCE-cc-tcb-root_1.crt)):
```

Digest: 84899aed3c9e87675ff809f5fea3e6f8873553d1f0100ddb9ae332692825acce738f45bdec278a4098d1c27e49537143

Firmware URL: gs://gce_tcb_integrity/ovmf_x64_csm/84899aed3c9e87675ff809f5fea3e6f8873553d1f0100ddb9ae332692825acce738f45bdec278a4098d1c27e49537143.fd
```

The endorsement contains measurements for all vCPU configurations (1, 2, 4, 8, 16, 24, 32, 48, 64, 80, 96, 112, 128, 224, 240), ensuring you get the correct measurement for your VM configuration.

## References

- [Google Cloud Confidential VM Attestation](https://docs.cloud.google.com/confidential-computing/confidential-vm/docs/attestation)
- [Verify Confidential VM Firmware](https://docs.cloud.google.com/confidential-computing/confidential-vm/docs/verify-firmware)
- [gce-tcb-verifier](https://github.com/google/gce-tcb-verifier) - Google's TCB verification tools
- [gcetcbendorsement](https://github.com/google/gce-tcb-verifier/tree/main/gcetcbendorsement) - Endorsement extraction tool
- [snpguest](https://github.com/virtee/snpguest) - SNP guest attestation utility
- [sev-snp-measure](https://github.com/virtee/sev-snp-measure) - SEV-SNP measurement calculator
- [go-tpm-tools](https://github.com/google/go-tpm-tools) - TPM 2.0 tools
- [go-sev-guest](https://github.com/google/go-sev-guest) - SEV guest library
- [GCE Confidential Computing Root Certificate](https://pki.goog/cloud_integrity/GCE-cc-tcb-root_1.crt)
