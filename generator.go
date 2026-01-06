package main

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"
)

type NameType string

const (
	PersonName   NameType = "person"
	BusinessName NameType = "business"
	UsernameName NameType = "username"
	FantasyName  NameType = "fantasy"
)

type GeneratorOptions struct {
	Type        NameType
	Gender      string // "male", "female", "any"
	Culture     string // "english", "japanese", "spanish", "french", "german"
	Count       int
	MinLength   int
	MaxLength   int
	IncludeNumbers bool
	Format      string // "first", "last", "full", "initials"
}

type NameGenerator struct {
	Options *GeneratorOptions
	rng     *rand.Rand
}

func NewNameGenerator(options *GeneratorOptions) *NameGenerator {
	return &NameGenerator{
		Options: options,
		rng:     rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (ng *NameGenerator) Generate() []string {
	var names []string
	
	for i := 0; i < ng.Options.Count; i++ {
		var name string
		
		switch ng.Options.Type {
		case PersonName:
			name = ng.generatePersonName()
		case BusinessName:
			name = ng.generateBusinessName()
		case UsernameName:
			name = ng.generateUsername()
		case FantasyName:
			name = ng.generateFantasyName()
		default:
			name = ng.generatePersonName()
		}
		
		// Apply length filters
		if ng.Options.MinLength > 0 && len(name) < ng.Options.MinLength {
			i-- // Retry
			continue
		}
		if ng.Options.MaxLength > 0 && len(name) > ng.Options.MaxLength {
			i-- // Retry
			continue
		}
		
		names = append(names, name)
	}
	
	return names
}

func (ng *NameGenerator) generatePersonName() string {
	var firstName, lastName string
	
	// Select name lists based on culture
	var maleNames, femaleNames, lastNameList []string
	
	if ng.Options.Culture != "" && ng.Options.Culture != "english" {
		if cultural, exists := culturalNames[ng.Options.Culture]; exists {
			maleNames = cultural["male"]
			femaleNames = cultural["female"]
			lastNameList = cultural["last"]
		} else {
			// Fallback to English
			maleNames = firstNamesMale
			femaleNames = firstNamesFemale
			lastNameList = lastNames
		}
	} else {
		maleNames = firstNamesMale
		femaleNames = firstNamesFemale
		lastNameList = lastNames
	}
	
	// Select first name based on gender
	switch strings.ToLower(ng.Options.Gender) {
	case "male":
		firstName = ng.randomChoice(maleNames)
	case "female":
		firstName = ng.randomChoice(femaleNames)
	default: // "any" or unspecified
		if ng.rng.Intn(2) == 0 {
			firstName = ng.randomChoice(maleNames)
		} else {
			firstName = ng.randomChoice(femaleNames)
		}
	}
	
	lastName = ng.randomChoice(lastNameList)
	
	// Apply format
	switch ng.Options.Format {
	case "first":
		return firstName
	case "last":
		return lastName
	case "initials":
		return fmt.Sprintf("%c.%c.", firstName[0], lastName[0])
	default: // "full"
		return fmt.Sprintf("%s %s", firstName, lastName)
	}
}

func (ng *NameGenerator) generateBusinessName() string {
	word1 := ng.randomChoice(businessWords1)
	word2 := ng.randomChoice(businessWords2)
	
	// Various business name formats
	formats := []string{
		"%s %s",
		"%s%s",
		"%s-%s",
		"%s & %s",
		"%s %s Inc.",
		"%s %s LLC",
		"%s %s Corp.",
		"The %s %s",
	}
	
	format := ng.randomChoice(formats)
	name := fmt.Sprintf(format, word1, word2)
	
	// Add numbers occasionally
	if ng.Options.IncludeNumbers && ng.rng.Intn(4) == 0 {
		number := ng.rng.Intn(99) + 1
		name = fmt.Sprintf("%s %d", name, number)
	}
	
	return name
}

func (ng *NameGenerator) generateUsername() string {
	adjective := ng.randomChoice(usernameAdjectives)
	noun := ng.randomChoice(usernameNouns)
	
	// Various username formats
	var formats []string
	
	if ng.Options.IncludeNumbers {
		formats = []string{
			"%s%s",
			"%s_%s",
			"%s%s%d",
			"%s_%s_%d",
			"%s%d%s",
			"%s%s%02d",
			"%s_%s%02d",
		}
	} else {
		formats = []string{
			"%s%s",
			"%s_%s",
			"%s-%s",
		}
	}
	
	format := ng.randomChoice(formats)
	
	if strings.Contains(format, "%d") {
		number := ng.rng.Intn(999) + 1
		if strings.Contains(format, "%02d") {
			return fmt.Sprintf(format, strings.ToLower(adjective), strings.ToLower(noun), number)
		} else {
			return fmt.Sprintf(format, strings.ToLower(adjective), strings.ToLower(noun), number)
		}
	} else {
		return fmt.Sprintf(format, strings.ToLower(adjective), strings.ToLower(noun))
	}
}

func (ng *NameGenerator) generateFantasyName() string {
	firstName := ng.randomChoice(fantasyFirstNames)
	lastName := ng.randomChoice(fantasyLastNames)
	
	// Apply format
	switch ng.Options.Format {
	case "first":
		return firstName
	case "last":
		return lastName
	case "initials":
		return fmt.Sprintf("%c.%c.", firstName[0], lastName[0])
	default: // "full"
		return fmt.Sprintf("%s %s", firstName, lastName)
	}
}

func (ng *NameGenerator) randomChoice(slice []string) string {
	if len(slice) == 0 {
		return ""
	}
	return slice[ng.rng.Intn(len(slice))]
}

func (ng *NameGenerator) GenerateWithStats() ([]string, map[string]interface{}) {
	names := ng.Generate()
	
	stats := map[string]interface{}{
		"total_generated": len(names),
		"type":           ng.Options.Type,
		"gender":         ng.Options.Gender,
		"culture":        ng.Options.Culture,
		"format":         ng.Options.Format,
	}
	
	// Calculate length statistics
	if len(names) > 0 {
		minLen, maxLen, totalLen := len(names[0]), len(names[0]), 0
		for _, name := range names {
			length := len(name)
			totalLen += length
			if length < minLen {
				minLen = length
			}
			if length > maxLen {
				maxLen = length
			}
		}
		
		stats["min_length"] = minLen
		stats["max_length"] = maxLen
		stats["avg_length"] = float64(totalLen) / float64(len(names))
	}
	
	return names, stats
}

func GetAvailableCultures() []string {
	cultures := []string{"english"}
	for culture := range culturalNames {
		cultures = append(cultures, culture)
	}
	return cultures
}

func ValidateOptions(options *GeneratorOptions) error {
	// Validate type
	validTypes := []NameType{PersonName, BusinessName, UsernameName, FantasyName}
	validType := false
	for _, t := range validTypes {
		if options.Type == t {
			validType = true
			break
		}
	}
	if !validType {
		return fmt.Errorf("invalid type: %s", options.Type)
	}
	
	// Validate gender
	if options.Gender != "" {
		validGenders := []string{"male", "female", "any"}
		validGender := false
		for _, g := range validGenders {
			if strings.ToLower(options.Gender) == g {
				validGender = true
				break
			}
		}
		if !validGender {
			return fmt.Errorf("invalid gender: %s", options.Gender)
		}
	}
	
	// Validate culture
	if options.Culture != "" && options.Culture != "english" {
		if _, exists := culturalNames[options.Culture]; !exists {
			return fmt.Errorf("invalid culture: %s", options.Culture)
		}
	}
	
	// Validate count
	if options.Count <= 0 {
		return fmt.Errorf("count must be greater than 0")
	}
	
	// Validate lengths
	if options.MinLength < 0 {
		return fmt.Errorf("minimum length cannot be negative")
	}
	if options.MaxLength > 0 && options.MaxLength < options.MinLength {
		return fmt.Errorf("maximum length cannot be less than minimum length")
	}
	
	return nil
}