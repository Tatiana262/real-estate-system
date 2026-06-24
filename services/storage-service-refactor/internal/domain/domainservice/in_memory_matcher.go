package domainservice

import (
	"storage-service-refactor/internal/domain/aggregate"
	"storage-service-refactor/internal/domain/entity"

	"github.com/google/uuid"
)

const CosineDistanceInMemory = 0.3

func (s *ClusterMatcher) IsMatchInMemory(pub *entity.AdPublication, modifiedClusters map[uuid.UUID]*aggregate.PropertyCluster) *aggregate.PropertyCluster {

	for _, memCluster := range modifiedClusters {
		if memCluster.HasPublication(pub.SourceID) {
			return memCluster // Нашли точный дубликат в памяти
		}
	}

	if !pub.IsComparable() {
		return nil
	}

	for _, memCluster := range modifiedClusters {
		
		referencePub := memCluster.GetReferencePublicationFor(pub.SourceID.Source)
		if referencePub == nil || !referencePub.IsComparable() {
			continue
		}

		dist := cosineDistance(pub.Embedding, referencePub.Embedding)
		if dist <= CosineDistanceInMemory {

			if s.isStrictMatch(pub, referencePub) {
				return memCluster 
			}
		}

	}

	return nil
}


func cosineDistance(a, b []float32) float32 {
	var dot float32
	for i := range a {
		dot += a[i] * b[i]
	}

	return 1.0 - dot
}
