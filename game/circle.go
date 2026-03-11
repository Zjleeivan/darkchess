package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
)

// 修复后的着色器
const shaderSrc = `
package main

var Center vec2
var Radius float
var InnerRadius float
var BorderWidth float
var MainColor vec4
var BorderColor vec4
var Mode int

func Fragment(position vec4, texCoord vec2, color vec4) vec4 {
dist := distance(position.xy, Center)
aa := 0.8 // 抗锯齿系数

// 实心圆
if Mode == 0 {
alpha := 1.0 - smoothstep(Radius-aa, Radius+aa, dist)
if alpha < 0.01 { discard() }
return vec4(MainColor.rgb, MainColor.a * alpha)
}

// 圆环
if Mode == 1 {
innerAlpha := smoothstep(InnerRadius-aa, InnerRadius+aa, dist)
outerAlpha := 1.0 - smoothstep(Radius-aa, Radius+aa, dist)
alpha := innerAlpha * outerAlpha
if alpha < 0.01 { discard() }
return vec4(MainColor.rgb, MainColor.a * alpha)
}

// 渐变圆
if Mode == 2 {
alpha := 1.0 - smoothstep(0, Radius, dist)
if alpha < 0.01 { discard() }
return vec4(MainColor.rgb, MainColor.a * alpha)
}

// 边框圆（修复版）- 实心圆带边框
// --- 模式 3: 修复后的边框圆 ---
// 定义边框的内外边缘
borderOuter := Radius
borderInner := Radius - BorderWidth 

// 1. 计算【边框环】的透明度
// 原理：外圆的"内部" 减去 内圆的"内部" = 圆环
// smoothstep(a-b, a+b, dist) 产生从 a-b 到 a+b 的平滑过渡
outerMask := 1.0 - smoothstep(borderOuter - aa, borderOuter + aa, dist) // 外圆内部
innerMask := 1.0 - smoothstep(borderInner - aa, borderInner + aa, dist) // 内圆内部
borderAlpha := outerMask - innerMask  // 相减得到环形区域

// 2. 计算【中心填充】的透明度
// 原理：只需要画一个半径为 borderInner 的实心圆
fillAlpha := 1.0 - smoothstep(borderInner - aa, borderInner + aa, dist)

// 3. 颜色混合
// 优先绘制边框（因为它在上层）
if borderAlpha > 0.01 {
return vec4(BorderColor.rgb, BorderColor.a * borderAlpha)
}

// 再绘制填充
if fillAlpha > 0.01 {
return vec4(MainColor.rgb, MainColor.a * fillAlpha)
}

// 其余部分丢弃
discard()
return vec4(0)
}
`

// Circle 圆形绘制器
type Circle struct {
	shader *ebiten.Shader
}

// NewCircle 创建圆形绘制器
func NewCircle() (*Circle, error) {
	shader, err := ebiten.NewShader([]byte(shaderSrc))
	if err != nil {
		return nil, err
	}
	return &Circle{shader: shader}, nil
}

// Close 释放资源
func (c *Circle) Close() {
	if c.shader != nil {
		c.shader.Dispose()
	}
}

// Draw 实心圆
func (c *Circle) Draw(screen *ebiten.Image, x, y, r float64, clr color.Color) {
	c.draw(screen, x, y, r, 0, 0, clr, color.Black, 0)
}

// DrawRing 圆环
func (c *Circle) DrawRing(screen *ebiten.Image, x, y, outerR, innerR float64, clr color.Color) {
	c.draw(screen, x, y, outerR, innerR, 0, clr, color.Black, 1)
}

// DrawGradient 渐变圆
func (c *Circle) DrawGradient(screen *ebiten.Image, x, y, r float64, clr color.Color) {
	c.draw(screen, x, y, r, 0, 0, clr, color.Black, 2)
}

// DrawBorder 带边框的圆（修复版）- 实心圆 + 边框
func (c *Circle) DrawBorder(screen *ebiten.Image, x, y, r, borderWidth float64,
	fillClr, borderClr color.Color) {
	c.draw(screen, x, y, r, 0, borderWidth, fillClr, borderClr, 3)
}

// draw 内部方法
func (c *Circle) draw(screen *ebiten.Image, x, y, r, innerR, borderW float64,
	mainClr, borderClr color.Color, mode int) {
	if c.shader == nil {
		return
	}

	// 转换颜色
	mr, mg, mb, ma := mainClr.RGBA()
	br, bg, bb, ba := borderClr.RGBA()

	mainColorVec := []float32{
		float32(mr) / 65535.0,
		float32(mg) / 65535.0,
		float32(mb) / 65535.0,
		float32(ma) / 65535.0,
	}

	borderColorVec := []float32{
		float32(br) / 65535.0,
		float32(bg) / 65535.0,
		float32(bb) / 65535.0,
		float32(ba) / 65535.0,
	}

	op := &ebiten.DrawRectShaderOptions{}
	op.Uniforms = map[string]interface{}{
		"Center":      []float32{float32(x), float32(y)},
		"Radius":      float32(r),
		"InnerRadius": float32(innerR),
		"BorderWidth": float32(borderW),
		"MainColor":   mainColorVec,
		"BorderColor": borderColorVec,
		"Mode":        mode,
	}

	// 计算绘制区域
	size := int(r * 2)
	if mode == 3 && borderW > 0 {
		size = int((r + borderW) * 2) // 边框圆要包含边框
	}
	if mode == 1 && innerR > 0 {
		size = int(r * 2) // 圆环用外半径
	}

	op.GeoM.Translate(x-float64(size)/2, y-float64(size)/2)
	screen.DrawRectShader(size, size, c.shader, op)
}

// 预定义颜色
var (
	White  = color.RGBA{255, 255, 255, 255}
	Black  = color.RGBA{0, 0, 0, 255}
	Red    = color.RGBA{255, 0, 0, 255}
	Green  = color.RGBA{0, 255, 0, 255}
	Blue   = color.RGBA{0, 0, 255, 255}
	Yellow = color.RGBA{255, 255, 0, 255}
)
