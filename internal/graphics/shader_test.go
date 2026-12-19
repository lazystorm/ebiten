// Copyright 2026 The Ebitengine Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package graphics_test

import (
	"bufio"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2/internal/graphics"
	"github.com/hajimehoshi/ebiten/v2/internal/shaderir/glsl"
	"github.com/hajimehoshi/ebiten/v2/internal/shaderir/hlsl"
	"github.com/hajimehoshi/ebiten/v2/internal/shaderir/msl"
)

func TestCompileShaderUnitDirective(t *testing.T) {
	const fragment = `package main

func Fragment(dstPos vec4, src0Pos vec2, color vec4) vec4 {
	return dstPos
}`
	cases := []struct {
		name string
		src  string
		err  bool
	}{
		{
			name: "no directive",
			src:  fragment,
			err:  true,
		},
		{
			name: "texels",
			src:  "//kage:unit texels\n\n" + fragment,
			err:  true,
		},
		{
			name: "invalid value",
			src:  "//kage:unit foo\n\n" + fragment,
			err:  true,
		},
		{
			name: "pixels",
			src:  "//kage:unit pixels\n\n" + fragment,
			err:  false,
		},
		{
			name: "duplicated",
			src:  "//kage:unit pixels\n//kage:unit pixels\n\n" + fragment,
			err:  true,
		},
		{
			name: "pixels after a long line",
			src:  "// " + strings.Repeat("a", bufio.MaxScanTokenSize) + "\n//kage:unit pixels\n\n" + fragment,
			err:  false,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			_, err := graphics.CompileShader([]byte(c.src))
			if err == nil && c.err {
				t.Errorf("CompileShader must return an error but does not")
			} else if err != nil && !c.err {
				t.Errorf("CompileShader must not return an error but returned %v", err)
			}
		})
	}
}

func TestCompileShaderLinearSamplingAndEightImages(t *testing.T) {
	const src = `//kage:unit pixels

package main

func Fragment(dstPos vec4, src0Pos vec2, color vec4) vec4 {
	a := imageSrc0LinearAt(src0Pos)
	b := imageSrc0LinearUnsafeAt(src0Pos)
	c := imageSrc7LinearAtFromSrc0Pos(src0Pos)
	d := imageSrc7LinearUnsafeAtFromSrc0Pos(src0Pos)
	return (a + b + c + d) * 0.25
}
`
	ir, err := graphics.CompileShader([]byte(src))
	if err != nil {
		t.Fatalf("CompileShader failed: %v", err)
	}
	if ir.TextureCount != 8 {
		t.Fatalf("ir.TextureCount = %d, want 8", ir.TextureCount)
	}
	_, glslFrag := glsl.Compile(ir, glsl.GLSLVersionDefault)
	if !strings.Contains(glslFrag, "textureLod(T0,") || !strings.Contains(glslFrag, "textureLod(T7,") {
		t.Errorf("GLSL fragment missing textureLod for T0/T7:\n%s", glslFrag)
	}
	_, hlslFrag, _, _ := hlsl.Compile(ir)
	if !strings.Contains(hlslFrag, "SamplerState S0 : register(s0);") {
		t.Errorf("HLSL fragment missing SamplerState S0:\n%s", hlslFrag)
	}
	if !strings.Contains(hlslFrag, "T0.SampleLevel(S0,") || !strings.Contains(hlslFrag, "T7.SampleLevel(S0,") {
		t.Errorf("HLSL fragment missing SampleLevel for T0/T7:\n%s", hlslFrag)
	}
	mslSrc := msl.Compile(ir)
	if !strings.Contains(mslSrc, "constexpr sampler __linearSampler(coord::pixel, filter::linear, address::clamp_to_edge);") {
		t.Errorf("MSL missing __linearSampler:\n%s", mslSrc)
	}
	if !strings.Contains(mslSrc, "T0.sample(__linearSampler,") || !strings.Contains(mslSrc, "T7.sample(__linearSampler,") {
		t.Errorf("MSL missing linear sample for T0/T7:\n%s", mslSrc)
	}
}
