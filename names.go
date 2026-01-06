package main

// Name data collections for different categories and cultures
var firstNamesMale = []string{
	"James", "John", "Robert", "Michael", "William", "David", "Richard", "Joseph",
	"Thomas", "Christopher", "Charles", "Daniel", "Matthew", "Anthony", "Mark", "Donald",
	"Steven", "Paul", "Andrew", "Joshua", "Kenneth", "Kevin", "Brian", "George",
	"Timothy", "Ronald", "Jason", "Edward", "Jeffrey", "Ryan", "Jacob", "Gary",
	"Nicholas", "Eric", "Jonathan", "Stephen", "Larry", "Justin", "Scott", "Brandon",
	"Benjamin", "Samuel", "Gregory", "Alexander", "Patrick", "Frank", "Raymond", "Jack",
}

var firstNamesFemale = []string{
	"Mary", "Patricia", "Jennifer", "Linda", "Elizabeth", "Barbara", "Susan", "Jessica",
	"Sarah", "Karen", "Nancy", "Lisa", "Betty", "Helen", "Sandra", "Donna",
	"Carol", "Ruth", "Sharon", "Michelle", "Laura", "Sarah", "Kimberly", "Deborah",
	"Dorothy", "Lisa", "Nancy", "Karen", "Betty", "Helen", "Sandra", "Donna",
	"Carol", "Ruth", "Sharon", "Michelle", "Laura", "Emily", "Ashley", "Emma",
	"Olivia", "Sophia", "Abigail", "Isabella", "Madison", "Samantha", "Elizabeth", "Ashley",
}

var lastNames = []string{
	"Smith", "Johnson", "Williams", "Brown", "Jones", "Garcia", "Miller", "Davis",
	"Rodriguez", "Martinez", "Hernandez", "Lopez", "Gonzalez", "Wilson", "Anderson", "Thomas",
	"Taylor", "Moore", "Jackson", "Martin", "Lee", "Perez", "Thompson", "White",
	"Harris", "Sanchez", "Clark", "Ramirez", "Lewis", "Robinson", "Walker", "Young",
	"Allen", "King", "Wright", "Scott", "Torres", "Nguyen", "Hill", "Flores",
	"Green", "Adams", "Nelson", "Baker", "Hall", "Rivera", "Campbell", "Mitchell",
}

var fantasyFirstNames = []string{
	"Aeliana", "Theron", "Lyralei", "Kael", "Seraphina", "Darius", "Elara", "Zephyr",
	"Aria", "Orion", "Luna", "Phoenix", "Raven", "Atlas", "Nova", "Sage",
	"Ember", "Storm", "River", "Sky", "Dawn", "Blaze", "Frost", "Thorn",
	"Ivy", "Rose", "Jade", "Ruby", "Pearl", "Opal", "Onyx", "Crystal",
	"Draven", "Kieran", "Lysander", "Evander", "Caspian", "Lucian", "Adrian", "Damien",
	"Celeste", "Aurora", "Stella", "Iris", "Violet", "Hazel", "Willow", "Autumn",
}

var fantasyLastNames = []string{
	"Shadowbane", "Stormwind", "Nightfall", "Dawnbreaker", "Frostborn", "Fireforge",
	"Moonwhisper", "Starweaver", "Thornfield", "Ravencrest", "Goldleaf", "Silverstone",
	"Ironwood", "Blackthorn", "Whitehawk", "Greycloak", "Redmane", "Bluestone",
	"Swiftarrow", "Strongarm", "Lightbringer", "Darkbane", "Flameheart", "Icevein",
	"Windwalker", "Earthshaker", "Voidcaller", "Soulrender", "Mindbreaker", "Heartseeker",
	"Dragonborn", "Wolfsbane", "Eagleeye", "Bearclaw", "Lionheart", "Serpentine",
}

var businessWords1 = []string{
	"Global", "Dynamic", "Innovative", "Strategic", "Advanced", "Premier", "Elite", "Prime",
	"Alpha", "Beta", "Omega", "Apex", "Summit", "Peak", "Core", "Central",
	"United", "Allied", "Integrated", "Consolidated", "Universal", "International", "National", "Regional",
	"Digital", "Tech", "Smart", "Cyber", "Virtual", "Cloud", "Data", "Info",
	"Green", "Eco", "Bio", "Organic", "Natural", "Pure", "Clean", "Fresh",
	"Fast", "Quick", "Rapid", "Swift", "Instant", "Express", "Turbo", "Speed",
}

var businessWords2 = []string{
	"Solutions", "Systems", "Technologies", "Innovations", "Enterprises", "Industries", "Corporation", "Group",
	"Partners", "Associates", "Consulting", "Services", "Resources", "Dynamics", "Ventures", "Holdings",
	"Networks", "Platforms", "Frameworks", "Architectures", "Infrastructures", "Operations", "Management", "Development",
	"Analytics", "Intelligence", "Insights", "Strategies", "Methodologies", "Approaches", "Concepts", "Designs",
	"Labs", "Studios", "Works", "Forge", "Factory", "Workshop", "Hub", "Center",
	"Alliance", "Coalition", "Syndicate", "Collective", "Union", "Federation", "League", "Assembly",
}

var usernameAdjectives = []string{
	"Cool", "Epic", "Awesome", "Super", "Mega", "Ultra", "Hyper", "Turbo",
	"Swift", "Quick", "Fast", "Rapid", "Lightning", "Thunder", "Storm", "Blaze",
	"Dark", "Shadow", "Night", "Moon", "Star", "Sun", "Fire", "Ice",
	"Red", "Blue", "Green", "Gold", "Silver", "Black", "White", "Purple",
	"Wild", "Fierce", "Bold", "Brave", "Strong", "Mighty", "Power", "Force",
	"Silent", "Hidden", "Secret", "Mystery", "Magic", "Mystic", "Ancient", "Eternal",
}

var usernameNouns = []string{
	"Wolf", "Eagle", "Tiger", "Lion", "Bear", "Fox", "Hawk", "Raven",
	"Dragon", "Phoenix", "Griffin", "Unicorn", "Pegasus", "Sphinx", "Kraken", "Hydra",
	"Warrior", "Knight", "Mage", "Wizard", "Archer", "Rogue", "Paladin", "Monk",
	"Hunter", "Ranger", "Scout", "Guardian", "Defender", "Champion", "Hero", "Legend",
	"Storm", "Thunder", "Lightning", "Blaze", "Frost", "Shadow", "Light", "Void",
	"Blade", "Sword", "Arrow", "Shield", "Hammer", "Axe", "Staff", "Wand",
}

var culturalNames = map[string]map[string][]string{
	"japanese": {
		"male":   {"Hiroshi", "Takeshi", "Akira", "Kenji", "Yuki", "Satoshi", "Ryu", "Hideo"},
		"female": {"Sakura", "Yuki", "Akiko", "Emiko", "Haruka", "Miyuki", "Naomi", "Rei"},
		"last":   {"Tanaka", "Suzuki", "Takahashi", "Watanabe", "Ito", "Yamamoto", "Nakamura", "Kobayashi"},
	},
	"spanish": {
		"male":   {"Carlos", "Miguel", "Jose", "Antonio", "Francisco", "Manuel", "David", "Juan"},
		"female": {"Maria", "Carmen", "Josefa", "Isabel", "Ana", "Dolores", "Pilar", "Teresa"},
		"last":   {"Garcia", "Rodriguez", "Martinez", "Hernandez", "Lopez", "Gonzalez", "Perez", "Sanchez"},
	},
	"french": {
		"male":   {"Pierre", "Jean", "Michel", "Philippe", "Alain", "Patrick", "Daniel", "Bernard"},
		"female": {"Marie", "Nathalie", "Isabelle", "Sylvie", "Catherine", "Françoise", "Monique", "Christine"},
		"last":   {"Martin", "Bernard", "Dubois", "Thomas", "Robert", "Richard", "Petit", "Durand"},
	},
	"german": {
		"male":   {"Hans", "Klaus", "Wolfgang", "Manfred", "Helmut", "Gerhard", "Horst", "Dieter"},
		"female": {"Ursula", "Ingrid", "Helga", "Gisela", "Monika", "Christa", "Renate", "Elfriede"},
		"last":   {"Müller", "Schmidt", "Schneider", "Fischer", "Weber", "Meyer", "Wagner", "Becker"},
	},
}