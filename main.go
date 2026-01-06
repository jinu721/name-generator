package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	var (
		nameType       = flag.String("type", "person", "Type of name (person, business, username, fantasy)")
		gender         = flag.String("gender", "any", "Gender for person names (male, female, any)")
		culture        = flag.String("culture", "english", "Culture for person names")
		count          = flag.Int("count", 10, "Number of names to generate")
		minLength      = flag.Int("min-length", 0, "Minimum name length")
		maxLength      = flag.Int("max-length", 0, "Maximum name length (0 = no limit)")
		includeNumbers = flag.Bool("numbers", false, "Include numbers in usernames/business names")
		format         = flag.String("format", "full", "Name format (first, last, full, initials)")
		showStats      = flag.Bool("stats", false, "Show generation statistics")
		listCultures   = flag.Bool("list-cultures", false, "List available cultures")
		help           = flag.Bool("help", false, "Show help message")
	)

	flag.Usage = showUsage
	flag.Parse()

	if *help {
		showUsage()
		return
	}

	if *listCultures {
		fmt.Println("Available cultures:")
		for _, culture := range GetAvailableCultures() {
			fmt.Printf("  - %s\n", culture)
		}
		return
	}

	// Create options
	options := &GeneratorOptions{
		Type:           NameType(*nameType),
		Gender:         *gender,
		Culture:        *culture,
		Count:          *count,
		MinLength:      *minLength,
		MaxLength:      *maxLength,
		IncludeNumbers: *includeNumbers,
		Format:         *format,
	}

	// Validate options
	if err := ValidateOptions(options); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	// Create generator
	generator := NewNameGenerator(options)

	// Generate names
	var names []string
	var stats map[string]interface{}

	if *showStats {
		names, stats = generator.GenerateWithStats()
	} else {
		names = generator.Generate()
	}

	// Display results
	fmt.Printf("Generated %s names:\n", *nameType)
	fmt.Println(strings.Repeat("-", 40))

	for i, name := range names {
		fmt.Printf("%2d. %s\n", i+1, name)
	}

	// Show statistics if requested
	if *showStats {
		fmt.Println(strings.Repeat("-", 40))
		fmt.Println("Statistics:")
		fmt.Printf("  Type: %v\n", stats["type"])
		if stats["gender"] != "" {
			fmt.Printf("  Gender: %v\n", stats["gender"])
		}
		if stats["culture"] != "" {
			fmt.Printf("  Culture: %v\n", stats["culture"])
		}
		if stats["format"] != "" {
			fmt.Printf("  Format: %v\n", stats["format"])
		}
		fmt.Printf("  Total Generated: %v\n", stats["total_generated"])
		if minLen, exists := stats["min_length"]; exists {
			fmt.Printf("  Length Range: %v - %v characters\n", minLen, stats["max_length"])
			fmt.Printf("  Average Length: %.1f characters\n", stats["avg_length"])
		}
	}
}

func showUsage() {
	fmt.Println("Random Name Generator - Generate names for various purposes")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  namegen [options]")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -type string         Type of name: person, business, username, fantasy (default: person)")
	fmt.Println("  -gender string       Gender for person names: male, female, any (default: any)")
	fmt.Println("  -culture string      Culture for person names: english, japanese, spanish, french, german (default: english)")
	fmt.Println("  -count int           Number of names to generate (default: 10)")
	fmt.Println("  -min-length int      Minimum name length (default: 0)")
	fmt.Println("  -max-length int      Maximum name length, 0 = no limit (default: 0)")
	fmt.Println("  -numbers             Include numbers in usernames/business names")
	fmt.Println("  -format string       Name format: first, last, full, initials (default: full)")
	fmt.Println("  -stats               Show generation statistics")
	fmt.Println("  -list-cultures       List available cultures")
	fmt.Println("  -help                Show this help message")
	fmt.Println()
	fmt.Println("Name Types:")
	fmt.Println("  person     - Real person names (first + last)")
	fmt.Println("  business   - Company/business names")
	fmt.Println("  username   - Internet usernames")
	fmt.Println("  fantasy    - Fantasy character names")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  namegen                                    # 10 random person names")
	fmt.Println("  namegen -type business -count 5            # 5 business names")
	fmt.Println("  namegen -type username -numbers -count 20  # 20 usernames with numbers")
	fmt.Println("  namegen -type person -gender female -culture japanese  # Japanese female names")
	fmt.Println("  namegen -type fantasy -format first -count 15          # 15 fantasy first names")
	fmt.Println("  namegen -type person -min-length 8 -max-length 15      # Names 8-15 chars long")
	fmt.Println("  namegen -stats -count 50                   # Generate with statistics")
	fmt.Println()
	fmt.Println("Cultures:")
	fmt.Println("  english    - English/American names")
	fmt.Println("  japanese   - Japanese names")
	fmt.Println("  spanish    - Spanish names")
	fmt.Println("  french     - French names")
	fmt.Println("  german     - German names")
	fmt.Println()
	fmt.Println("Formats (for person/fantasy names):")
	fmt.Println("  full       - First Last (default)")
	fmt.Println("  first      - First name only")
	fmt.Println("  last       - Last name only")
	fmt.Println("  initials   - F.L. format")
}