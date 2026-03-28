/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package codegen

import "strings"

const GeneratedFileHeader = `/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/`

func WriteGeneratedFileHeader(b *strings.Builder) {
	b.WriteString(GeneratedFileHeader)
	b.WriteString("\n\n")
}
