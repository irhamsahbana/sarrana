package pkg

import "errors"

func CalculateNewVector(oldVector []float32, additionalVector []float32, weight float32) ([]float32, error) {
	alpha := float32(0.7) // Retaining factor for old preferences
	size := 1024          // Size of the vector

	newVector := make([]float32, size)

	if len(oldVector) != size || len(additionalVector) != size {
		return nil, errors.New("vector size mismatch")
	}

	for i := 0; i < size; i++ {
		newVector[i] = alpha*oldVector[i] + float32((1-alpha))*(additionalVector[i]*weight)
	}

	return newVector, nil
}
