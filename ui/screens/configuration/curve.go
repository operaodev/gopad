package configuration

import "github.com/operaodev/gopad/services"

// AnalogCurvePoint is one control point of an analog response curve in the
// firmware's 0..255 grid.
type AnalogCurvePoint struct {
	X byte
	Y byte
}

// AnalogCurvePreset names one of KeyLinker's built-in responses.
type AnalogCurvePreset uint8

const (
	AnalogCurvePresetDefault AnalogCurvePreset = iota
	AnalogCurvePresetQuick
	AnalogCurvePresetSlow
	AnalogCurvePresetSmooth
	AnalogCurvePresetFine
	AnalogCurvePresetCustom
)

// Preset returns the curve for a built-in response. Custom has no fixed curve.
func (p AnalogCurvePreset) Preset() (services.AnalogCurve, bool) {
	switch p {
	case AnalogCurvePresetDefault:
		return services.AnalogCurveDefault, true
	case AnalogCurvePresetQuick:
		return services.AnalogCurveQuick, true
	case AnalogCurvePresetSlow:
		return services.AnalogCurveSlow, true
	case AnalogCurvePresetSmooth:
		return services.AnalogCurveSmooth, true
	case AnalogCurvePresetFine:
		return services.AnalogCurveFine, true
	default:
		return services.AnalogCurve{}, false
	}
}

// AnalogCurvePresetOf returns the built-in response matching the curve, or
// Custom when it does not match any preset.
func AnalogCurvePresetOf(curve services.AnalogCurve) AnalogCurvePreset {
	presets := [...]AnalogCurvePreset{
		AnalogCurvePresetDefault,
		AnalogCurvePresetQuick,
		AnalogCurvePresetSlow,
		AnalogCurvePresetSmooth,
		AnalogCurvePresetFine,
	}
	for _, preset := range presets {
		if values, ok := preset.Preset(); ok && values == curve {
			return preset
		}
	}
	return AnalogCurvePresetCustom
}

// curvePoints returns both control points of the curve.
func curvePoints(curve services.AnalogCurve) (AnalogCurvePoint, AnalogCurvePoint) {
	return AnalogCurvePoint{X: curve[0], Y: curve[1]},
		AnalogCurvePoint{X: curve[2], Y: curve[3]}
}

// withFirstCurve moves the first control point while keeping both points
// ordered as the firmware expects.
func withFirstCurve(curve services.AnalogCurve, point AnalogCurvePoint) services.AnalogCurve {
	second := AnalogCurvePoint{X: curve[2], Y: curve[3]}
	return services.AnalogCurve{
		min(point.X, second.X),
		min(point.Y, second.Y),
		second.X,
		second.Y,
	}
}

// withSecondCurve moves the second control point while keeping both points
// ordered as the firmware expects.
func withSecondCurve(curve services.AnalogCurve, point AnalogCurvePoint) services.AnalogCurve {
	return services.AnalogCurve{
		curve[0],
		curve[1],
		max(point.X, curve[0]),
		max(point.Y, curve[1]),
	}
}
