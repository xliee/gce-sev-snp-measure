// Copyright 2026 Xliee
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// The measure tool calculates SEV-SNP measurements from a firmware file
package main

import (
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/google/gce-tcb-verifier/sev"
	sgpb "github.com/google/go-sev-guest/proto/sevsnp"
)

var (
	firmware = flag.String("firmware", "", "Path to firmware file (.fd)")
	vcpus    = flag.Int("vcpus", 1, "Number of vCPUs at launch (default: 1)")
	product  = flag.String("product", "milan", "SEV-SNP product: milan or genoa (default: milan)")
)

func main() {
	flag.Parse()

	if *firmware == "" {
		fmt.Fprintf(os.Stderr, "Error: --firmware flag is required\n")
		flag.Usage()
		os.Exit(1)
	}

	// Read firmware file
	fw, err := os.ReadFile(*firmware)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading firmware file: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Firmware file: %s\n", *firmware)
	fmt.Printf("Firmware size: %d bytes (%.2f MB)\n", len(fw), float64(len(fw))/1024/1024)

	calculateSevSnp(fw)
}

func calculateSevSnp(fw []byte) {
	// Parse product
	var productName sgpb.SevProduct_SevProductName
	switch strings.ToLower(*product) {
	case "milan":
		productName = sgpb.SevProduct_SEV_PRODUCT_MILAN
	case "genoa":
		productName = sgpb.SevProduct_SEV_PRODUCT_GENOA
	default:
		fmt.Fprintf(os.Stderr, "Error: unknown product '%s'. Valid products: milan, genoa\n", *product)
		os.Exit(1)
	}

	fmt.Println("=== SEV-SNP Measurement ===")
	fmt.Printf("Product: %s\n", *product)
	fmt.Printf("vCPUs: %d\n", *vcpus)

	// Calculate measurement
	meas, err := sev.LaunchDigest(&sev.LaunchOptions{
		Vcpus:   *vcpus,
		Product: productName,
	}, fw)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error calculating SEV-SNP measurement: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Measurement (hex): %s\n", hex.EncodeToString(meas))
	fmt.Printf("Measurement (bytes): %d bytes\n", len(meas))
}
