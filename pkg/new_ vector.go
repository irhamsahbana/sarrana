package pkg

func CalculateNewVector(oldVector []float32, additionalVector []float32, weight float32) []float32 {
	alpha := float32(0.7) // Retaining factor for old preferences
	size := 1024          // Size of the vector

	newVector := make([]float32, size)

	for i := 0; i < size; i++ {
		newVector[i] = alpha*oldVector[i] + float32((1-alpha))*(additionalVector[i]*weight)
	}

	return newVector
}
