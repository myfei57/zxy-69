package flow

func MassToVolume(massKg float64, densityKgPerCubicMeter float64) float64 {
	if densityKgPerCubicMeter <= 0 {
		return 0
	}
	return massKg / densityKgPerCubicMeter
}

func VolumeToMass(volumeCubicMeter float64, densityKgPerCubicMeter float64) float64 {
	if densityKgPerCubicMeter <= 0 {
		return 0
	}
	return volumeCubicMeter * densityKgPerCubicMeter
}
