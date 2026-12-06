package proteintranslation

import (
	"errors"
)

const (
	methionine    = "Methionine"
	phenylalanine = "Phenylalanine"
	leucine       = "Leucine"
	serine        = "Serine"
	tyrosine      = "Tyrosine"
	cysteine      = "Cysteine"
	tryptophan    = "Tryptophan"
	stop          = "STOP"
)

var codonToAmino = map[string]string{
	"AUG": methionine,
	"UUU": phenylalanine,
	"UUC": phenylalanine,
	"UUA": leucine,
	"UUG": leucine,
	"UCU": serine,
	"UCC": serine,
	"UCA": serine,
	"UCG": serine,
	"UAU": tyrosine,
	"UAC": tyrosine,
	"UGU": cysteine,
	"UGC": cysteine,
	"UGG": tryptophan,
	"UAA": stop,
	"UAG": stop,
	"UGA": stop,
}

var (
	ErrInvalidBase = errors.New("invalid base")
	ErrStop        = errors.New("STOP")
)

func FromRNA(rna string) ([]string, error) {
	result := make([]string, 0, len(rna)/3)

	for i := 0; i < len(rna); i += 3 {
		endIndex := i + 3
		if endIndex > len(rna) {
			return nil, ErrInvalidBase
		}

		amino, exists := codonToAmino[rna[i:endIndex]]

		if !exists {
			return result, ErrInvalidBase
		}
		if amino == stop {
			break
		}

		result = append(result, amino)
	}

	return result, nil
}

func FromCodon(codon string) (string, error) {
	result, exists := codonToAmino[codon]

	if !exists {
		return "", ErrInvalidBase
	}
	if result == stop {
		return "", ErrStop
	}

	return result, nil
}
