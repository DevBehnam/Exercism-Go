package proteintranslation

import (
	"fmt"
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

func FromRNA(rna string) (result []string, err error) {
	for i := 0; i < len(rna)-3; i += 3 {
		amino, err := FromCodon(rna[i : i+3])
		if err != nil {
			return result, err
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
		return "", fmt.Errorf("%s codon not found", codon)
	}

	return result, nil
}
