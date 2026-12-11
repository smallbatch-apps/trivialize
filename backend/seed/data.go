package seed

import (
	"time"

	"github.com/google/uuid"
	"github.com/smallbatch-apps/trivialize/backend/models"
)

var PredefinedTags = map[string]models.Tag{
	"Literature": {ID: uuid.MustParse("0cc875a9-7338-495a-94b1-5aa28bf2bbd9"), Text: "Literature", Colour: "#92400E", IconColour: "#FBBF24", IconSecondaryColour: "#B45309", Icon: "books"},
	"Film":       {ID: uuid.MustParse("eae15870-b4b2-440f-b36e-78ef517e8bbe"), Text: "Film", Colour: "", IconColour: "#1F2937", IconSecondaryColour: "#7DD3FC", Icon: "film"},
	"Sports":     {ID: uuid.MustParse("604abd8b-11e0-419a-ab91-ab8abf430244"), Text: "Sports", Colour: "", IconColour: "#FAFAF9", IconSecondaryColour: "#44403C", Icon: "futbol"},
	"Music":      {ID: uuid.MustParse("607b3a19-04e8-4e35-b2c5-07cedd919695"), Text: "Music", Colour: "", IconColour: "#7E22CE", IconSecondaryColour: "#6B21A8", Icon: "music"},
	"Science":    {ID: uuid.MustParse("c948e09c-2606-4eb3-9461-8334b3f71135"), Text: "Science", Colour: "", IconColour: "", IconSecondaryColour: "", Icon: "atom-alt"},
	"Geography":  {ID: uuid.MustParse("213467cd-10a0-4d9b-9f50-26374dd62963"), Text: "Geography", Colour: "", IconColour: "#22C55E", IconSecondaryColour: "#38BDF8", Icon: "globe-africa"},
	"Nature":     {ID: uuid.MustParse("bb1d66ce-c7cf-43d4-a672-0d1006264ba0"), Text: "Nature", Colour: "", IconColour: "#854D0E", IconSecondaryColour: "#FDE047", Icon: "kiwi-bird"},
	"Gaming":     {ID: uuid.MustParse("f14334ea-7e8f-4dd6-b3ba-e4970f4c16bc"), Text: "Gaming", Colour: "", IconColour: "#D6D3D1", IconSecondaryColour: "#EF4444", Icon: "gamepad-alt"},
	"Easy":       {ID: uuid.MustParse("454df36f-34a0-4e75-ad28-e614873fae93"), Text: "Easy", Colour: "", IconColour: "#BEF264", IconSecondaryColour: "#EF4444", Icon: "shapes"},
	"Difficult":  {ID: uuid.MustParse("ce3bab2f-fec9-4b43-9fc1-53fcd0041f21"), Text: "Difficult", Colour: "", IconColour: "#F9A8D4", IconSecondaryColour: "#EC4899", Icon: "brain"},
	"Television": {ID: uuid.MustParse("9a46261d-db91-4c2e-8f65-3aefff8aeef1"), Text: "Television", Colour: "", IconColour: "#713F12", IconSecondaryColour: "#EC4899", Icon: "tv-retro"},
	"History":    {ID: uuid.MustParse("786f4936-8378-4bcd-a18f-8a78b9637dfb"), Text: "History", Colour: "", IconColour: "#A8A29E", IconSecondaryColour: "#D6D3D1", Icon: "landmark"},
	"Local":      {ID: uuid.MustParse("ccb5a554-8f9d-4aa8-ad11-8bc69f19ce5f"), Text: "Local", Colour: "", IconColour: "#A8A29E", IconSecondaryColour: "#D6D3D1", Icon: "map-marker-alt"},
}

type SeedQuestion struct {
	Text      string
	Type      models.QuestionType
	Answers   []models.Answer
	TagKeys   []string
	Documents []models.Document
}

func GetQuestions() []SeedQuestion {

	var questionsToSeed = []SeedQuestion{
		{
			Text: "In Doctor Who what does T.A.R.D.I.S. stand for?",
			Answers: []models.Answer{
				{
					Text: "Time And Relative Dimensions In Space",
				},
			},
			TagKeys: []string{"Television"},
			Documents: []models.Document{
				{
					Title:    "The TARDIS - Doctor Who",
					Location: "tardis-NKqRv8Exnz6Ja8qw5W6gguOfvhZ9zl.jpeg",
				},
			},
		},
		{
			Text: "Which musical interval was banned in the 13th Century",
			Type: models.QuestionTypeMultipleCorrect,
			Answers: []models.Answer{
				{Text: "None", Points: 3, Sort: 1},
				{Text: "Tritone", Points: 1, Sort: 2},
			},
		},
		{
			Text: "In The Lord of The Rings, what was Gollum's original name",
			Answers: []models.Answer{
				{Text: "Smeagol", Points: 1},
			},
			TagKeys: []string{"Literature", "Film"},
			Documents: []models.Document{
				{Location: "gollum-r3FAAvS2Sqqynxm9I4Hra78XKqnpQC.jpeg", Title: "Image of Gollum"},
			},
		},
		{
			Text: "What was the model number of the Red Dress Cylon in the Battlestar Galactica remake?",
			Type: models.QuestionTypeMultipleChoice,
			Answers: []models.Answer{
				{Text: "Seven of Nine", Points: 0, Sort: 1},
				{Text: "Number Six", Points: 1, Sort: 2},
				{Text: "Number Five", Points: 0, Sort: 3},
				{Text: "Patient Zero", Points: 0, Sort: 4},
			},
			TagKeys:   []string{"Television"},
			Documents: []models.Document{{Location: "cylon-6-7CUMBk6QaRAKIonfEJUtjMd2mHKtU6.jpg", Title: "Tricia Helfer image"}},
		},
		{
			Text: "In the Fallout Universe what year did the bombs drop?",
			Type: models.QuestionTypeMultipleChoice,
			Answers: []models.Answer{
				{Text: "1945", Points: 0, Sort: 1},
				{Text: "2025", Points: 0, Sort: 2},
				{Text: "2044", Points: 0, Sort: 3},
				{Text: "2077", Points: 1, Sort: 4},
			},
			TagKeys:   []string{"Gaming"},
			Documents: []models.Document{{Location: "fallout-Hqx5jDRnesJqMohWmTm2ytYUuljej0.jpg", Title: "Fallout logo hero image"}},
		},
		{
			Text: "What year did the Suez Canal open?",
			Type: models.QuestionTypeMultipleChoice,
			Answers: []models.Answer{
				{Text: "1860", Points: 0, Sort: 1},
				{Text: "1869", Points: 1, Sort: 2},
				{Text: "1906", Points: 0, Sort: 3},
				{Text: "1987", Points: 0, Sort: 4},
			},
			TagKeys: []string{"History"},
		},
		{
			Text:      "What is the capital of Thailand?",
			Answers:   []models.Answer{{Text: "Bangkok", Points: 1}},
			TagKeys:   []string{"Geography", "Easy"},
			Documents: []models.Document{{Location: "bangkok-Dn6dM4XV2VCIa1QvUs82OXt7Otnd2J.jpeg", Title: "Bangkok"}},
		},
		{
			Text:    "What is the most abundant metal in the human body?",
			Answers: []models.Answer{{Text: "Calcium", Points: 1}},
			TagKeys: []string{"Science"},
		},
		{
			Text: "One point for every actor who played a Doctor Who - canonical BBC TV series only",
			Type: models.QuestionTypeMultipleCorrect,
			Answers: []models.Answer{
				{Text: "William Hartnell", Points: 0.5, Sort: 1},
				{Text: "Patrick Troughton", Points: 0.5, Sort: 2},
				{Text: "Jon Pertwee", Points: 0.5, Sort: 3},
				{Text: "Tom Baker", Points: 0.5, Sort: 4},
				{Text: "Peter Davison", Points: 0.5, Sort: 5},
				{Text: "Colin Baker", Points: 0.5, Sort: 6},
				{Text: "Sylvester McCoy", Points: 0.5, Sort: 7},
				{Text: "Paul McGann", Points: 0.5, Sort: 8},
				{Text: "Christopher Eccleston", Points: 0.5, Sort: 9},
				{Text: "David Tennant", Points: 0.5, Sort: 10},
				{Text: "Matt Smith", Points: 0.5, Sort: 11},
				{Text: "Peter Capaldi", Points: 0.5, Sort: 12},
				{Text: "Jodie Whittaker", Points: 0.5, Sort: 13},
				{Text: "Ncuti Gatwa", Points: 0.5, Sort: 14},
			},
			TagKeys: []string{"Television"},
			Documents: []models.Document{
				{
					Location: "doctor-whos-4S186or4xKAeZXuwAtj8SbEg3K2DZ0.jpg",
					Title:    "Image of multiple Doctor Who Actors",
				},
			},
		},
		{
			Text:    "Coffee chain Starbucks takes its name from a character in which classic novel?",
			Answers: []models.Answer{{Text: "Moby Dick", Points: 1}},
			TagKeys: []string{"Literature"},
			Documents: []models.Document{
				{
					Location: "starbucks-QAFJnVs1HVSj7QGIFt1ZMh70TY6vfG.png",
					Title:    "Starbucks logo",
				},
			},
		},

		{
			Text: "In the recent (including and since 4) Fallout games, what does each letter of S.P.E.C.I.A.L. stand for?",
			Type: models.QuestionTypeMultipleCorrect,
			Answers: []models.Answer{
				{Text: "Strength", Points: 0.5, Sort: 1},
				{Text: "Perception", Points: 0.5, Sort: 2},
				{Text: "Endurance", Points: 0.5, Sort: 3},
				{Text: "Charisma", Points: 0.5, Sort: 4},
				{Text: "Intelligence", Points: 0.5, Sort: 5},
				{Text: "Agility", Points: 0.5, Sort: 6},
				{Text: "Luck", Points: 0.5, Sort: 7},
			},
			TagKeys:   []string{"Gaming"},
			Documents: []models.Document{{Location: "vault-boy-q7qq0GSex0Xlcvf8lgiPSkUQv3cwSt.png", Title: "Vault boy"}},
		},
		{
			Text:    "Also known as the Demon Barber of Fleet Street this English musical character's victims were then baked into pies.",
			Answers: []models.Answer{{Text: "Sweeney Todd", Points: 1}},
			TagKeys: []string{"Literature"},
		},
		{
			Text: "A cicerone is an expert on what topic?",
			Type: models.QuestionTypeMultipleChoice,
			Answers: []models.Answer{
				{Text: "Mushrooms", Points: 0, Sort: 1},
				{Text: "Beer", Points: 1, Sort: 2},
				{Text: "Food", Points: 0, Sort: 3},
				{Text: "Women", Points: 0, Sort: 4},
			},
		},
		{
			Text:    "An orrery is a model (often mechanical) of what?",
			Answers: []models.Answer{{Text: "The Solar System", Points: 1}},
			TagKeys: []string{"Science"},
		},
		{
			Text:    "Named for a Beatles song, she was the first discovered fossil of Australopithecus afarensis",
			Answers: []models.Answer{{Text: "Lucy", Points: 1}},
			TagKeys: []string{"Science"},
		},
		{
			Text: "In the year did the Chernobyl Disaster occur?",
			Type: models.QuestionTypeMultipleChoice,
			Answers: []models.Answer{
				{Text: "1979", Points: 0, Sort: 1},
				{Text: "1986", Points: 1, Sort: 2},
				{Text: "1989", Points: 0, Sort: 3},
				{Text: "1992", Points: 0, Sort: 4},
			},
			TagKeys: []string{"History"},
			Documents: []models.Document{
				{Location: "chernobyl-BIYUUYt4eUv6UDPWiuvwCjf1hnsZWQ.jpeg", Title: "Chernobyl disaster"},
			},
		},
		{
			Text: "What is the capital of Brazil?",
			Type: models.QuestionTypeMultipleChoice,
			Answers: []models.Answer{
				{Text: "Brasilia", Points: 1, Sort: 1},
				{Text: "São Paulo", Points: 0, Sort: 2},
				{Text: "Rio de Janeiro", Points: 0, Sort: 3},
				{Text: "Buenos Aires", Points: 0, Sort: 4},
			},
			TagKeys: []string{"Geography"},
			Documents: []models.Document{
				{
					Location: "brazil-christ.webp",
					Title:    "Brazil - Christ the Redeemer",
				},
			},
		},
		{
			Text:    "This classic Brazilian statue is known as Christ the...?",
			Type:    models.QuestionTypeSimple,
			Answers: []models.Answer{{Text: "Redeemer", Points: 1}},
			TagKeys: []string{"Geography"},
			Documents: []models.Document{
				{
					Location: "brazil-christ.webp",
					Title:    "Brazil - Christ the Redeemer",
				},
			},
		},
		{
			Text:    "Who was the first woman to win a Nobel Prize?",
			Answers: []models.Answer{{Text: "Marie Curie", Points: 1}},
			TagKeys: []string{"Science", "History"},
		},
		{
			Text:      "Who wrote the Sherlock Holmes novels?",
			Answers:   []models.Answer{{Text: "Sir Arthur Conan Doyle", Points: 1}},
			TagKeys:   []string{"Literature"},
			Documents: []models.Document{{Location: "sherlock-holmes-7GalWebDVywBaNSd9GP4066YThBVrC.jpeg", Title: "Sherlock Holmes"}},
		},
		{
			Text:    "Who was the first president of the United States of America?",
			Answers: []models.Answer{{Text: "George Washington", Points: 1}},
			TagKeys: []string{"History", "Easy"},
		},
		{
			Type:    models.QuestionTypeMultipleCorrect,
			Text:    "Name one of the two mammals that lays eggs.",
			Answers: []models.Answer{{Text: "Echidna", Points: 0.5}, {Text: "Platypus", Points: 0.5}},
			TagKeys: []string{"Science"},
		},
		{
			Text:    "What planet lies closest to the sun?",
			Answers: []models.Answer{{Text: "Mercury", Points: 1}},
			TagKeys: []string{"Science", "Easy"},
		},
		{
			Text:    "The Lord of the Rings was written by JRR Tolkien. But what does JRR stand for?",
			Answers: []models.Answer{{Text: "John Ronald Reuel", Points: 1}},
			TagKeys: []string{"Literature", "Difficult"},
		},
		{

			Type:      models.QuestionTypeTrueFalse,
			Text:      "True or False: The platypus is venomous.",
			Answers:   []models.Answer{{Text: "True", Points: 1}},
			TagKeys:   []string{"Nature"},
			Documents: []models.Document{{Location: "platypus-wcmqQUg96I2HLpK1h601eMPi5VMm5p.jpeg", Title: "Image of platypus"}},
		},
		{
			Type: models.QuestionTypeMultipleCorrect,
			Text: "A point for each name of the four replicants Blade Runner’s Deckard was originally sent to “retire”?",
			Answers: []models.Answer{
				{Text: "Priss", Points: 0.5},
				{Text: "Leon", Points: 0.5},
				{Text: "Roy Batty", Points: 0.5},
				{Text: "Zhora", Points: 0.5},
			},
			TagKeys:   []string{"Film"},
			Documents: []models.Document{{Location: "c7c3c627-322f-41fc-a483-957428f79f5b/blade-runner-miJDutGsMKAfL5SiiwkPi5tbx5Q3P3.jpg", Title: "Blade Runner poster"}},
		},
		{

			Text:    "Which STD is commonly referred to as The Clap?",
			Answers: []models.Answer{{Text: "Gonorrhea", Points: 1}},
			TagKeys: []string{"Science", "Nature"},
		},
		{
			Text:      "What’s the name of the possessed doll that starts killing in the Child’s Play series?",
			Answers:   []models.Answer{{Text: "Chucky", Points: 1}},
			TagKeys:   []string{"Film"},
			Documents: []models.Document{{Location: "chucky-n4latqk1az50FKzkizsVvhJi7RXTN5.png", Title: "Chucky from Childs Play"}},
		},
		{
			Text:    "What metal is the most electrically conductive?",
			Answers: []models.Answer{{Text: "Silver", Points: 1}},
			TagKeys: []string{"Science", "Difficult"},
		},
		{
			Text:    "What is the longest a person can theoretically serve as US president?",
			Answers: []models.Answer{{Text: "10 Years", Points: 1}},
			TagKeys: []string{"History", "Difficult"},
		},
		{
			Text:      "How many universities are in the famed Ivy League?",
			Answers:   []models.Answer{{Text: "8", Points: 1}},
			Documents: []models.Document{{Location: "harvard.webp", Title: "Harvard campus"}},
		},
		{
			Type: models.QuestionTypeMultipleCorrect,
			Text: "One point for each university you can name in the Ivy League",
			Answers: []models.Answer{
				{Text: "Yale", Points: 0.5},
				{Text: "Dartmouth", Points: 0.5},
				{Text: "Cornell", Points: 0.5},
				{Text: "Brown", Points: 0.5},
				{Text: "Harvard", Points: 0.5},
				{Text: "Columbia", Points: 0.5},
				{Text: "Princeton", Points: 0.5},
				{Text: "Pennsylvania", Points: 0.5},
			},
			TagKeys:   []string{"Difficult"},
			Documents: []models.Document{{Location: "yale-J5ZonT8sVxLpENQZuBWpYmjm5uQaBg.jpeg", Title: "Harvard campus"}},
		},
		{
			Text:    "Which is the only planet named for a Greek instead of Roman God?",
			Answers: []models.Answer{{Text: "Uranus", Points: 1}},
			TagKeys: []string{"Science"},
		},
		{
			Text:    "What is the largest moon in the solar system?",
			Answers: []models.Answer{{Text: "Ganymede", Points: 1}},
			TagKeys: []string{"Science"},
		},
		{
			Text:    "The planets Uranus, Saturn, Jupiter and Neptune are known as __ giants?",
			Answers: []models.Answer{{Text: "Gas", Points: 1}},
			TagKeys: []string{"Science", "Easy"},
		},
		{
			Text:      "Rounded to the nearest whole number, what percentage of the solar system’s mass is the sun?",
			Answers:   []models.Answer{{Text: "100%", Points: 1}},
			TagKeys:   []string{"Science"},
			Documents: []models.Document{{Location: "the-sun-1kPA05zisRZ0TjUNijT9NnqmXqAQZR.jpeg", Title: "Our sun"}},
		},
		{
			Text:    "What were the first names of the Wright Brothers?",
			Answers: []models.Answer{{Text: "Orville and Wilbur", Points: 1}},
			TagKeys: []string{"History", "Science"},
			Documents: []models.Document{
				{
					Location: "wright-brothers-xghJZnHNYC465XUqk6JilPxIMsO5S6.jpeg",
					Title:    "Orville and Wilbur Wright",
				},
			},
		},
		{
			Text:    "What is the best selling album of all time?",
			Answers: []models.Answer{{Text: "Thriller by Michael Jackson ", Points: 1}},
			TagKeys: []string{"Music"},
		},
		{
			Text:    "What sub-subatomic particle are protons and neutrons made out of?",
			Answers: []models.Answer{{Text: "Quarks", Points: 1}},
			TagKeys: []string{"Science"},
		},
		{
			Type: models.QuestionTypeMultipleChoice,
			Text: "Which of the following is not a valid type of quark?",
			Answers: []models.Answer{
				{Text: "Strange", Points: 0, Sort: 1},
				{Text: "Charm", Points: 0, Sort: 2},
				{Text: "Up", Points: 0, Sort: 3},
				{Text: "Clean", Points: 1, Sort: 4},
				{Text: "Bottom", Points: 0, Sort: 5},
			},
			TagKeys: []string{"Science"},
		},
		{
			Text:    "What do the letters in WD-40 stand for?",
			Answers: []models.Answer{{Text: "Water Displacement", Points: 1}},
			TagKeys: []string{"Science"},
		},
		{
			Type: models.QuestionTypeMultipleChoice,
			Text: "What does AR in the AR-15 stand for?",
			Answers: []models.Answer{
				{Text: "Assault Rifle", Points: 0, Sort: 1},
				{Text: "Automatic Rifle", Points: 0, Sort: 2},
				{Text: "Armalite", Points: 1, Sort: 3},
				{Text: "Armed Range", Points: 0, Sort: 4},
			},
			Documents: []models.Document{{Location: "ar15-M5oEVJDzVHnfJOpJCYD34fFm3B8mwj.jpeg", Title: "AR-15 image"}},
		},
		{
			Type:    models.QuestionTypeMultipleCorrect,
			Text:    "The offspring of a donkey and a horse is a what?",
			Answers: []models.Answer{{Text: "Mule", Points: 0.5}, {Text: "Hinney", Points: 0.5}},
			TagKeys: []string{"Science"},
		},
		{
			Text:    "The Olympics are held every how many years?",
			Answers: []models.Answer{{Text: "4", Points: 1}},
			TagKeys: []string{"Sports"},
		},
		{
			Text:    "Which sport is known as 'the beautiful game'?",
			Answers: []models.Answer{{Text: "Soccer", Points: 1}},
			TagKeys: []string{"Sports"},
		},
		{
			Text:    "What was the first city to host the Olympics twice?",
			Answers: []models.Answer{{Text: "Paris", Points: 1}},
			TagKeys: []string{"Sports", "History"},
		},
		{
			Type: models.QuestionTypeMultipleChoice,
			Text: "Thalassaphobia is the irrational fear of what?",
			Answers: []models.Answer{
				{Text: "The Dark", Points: 0, Sort: 1},
				{Text: "Clowns", Points: 0, Sort: 2},
				{Text: "The Ocean", Points: 1, Sort: 3},
				{Text: "The Number 13", Points: 0, Sort: 4},
			},
			TagKeys: []string{"Nature"},
		},
		{
			Text:    "In the Harry Potter Universe, Hogwarts is in what country?",
			Answers: []models.Answer{{Text: "Scotland", Points: 1}},
			TagKeys: []string{"Film", "Literature"},
			Documents: []models.Document{
				{
					Location: "hogwarts-la9w077RUP6nvtF5OX5p5NpYbj8ssz.jpeg",
					Title:    "Hogwarts School of Witches and Wizardry",
				},
			},
		},
		{
			Text:    "Samuel Langhorne Clemens was better known as which famous author?",
			Answers: []models.Answer{{Text: "Mark Twain", Points: 1}},
			TagKeys: []string{"Literature"},
		},
		{
			Text:    "The space telescope launched in 2022 was named for which astronomer?",
			Answers: []models.Answer{{Text: "James Webb", Points: 1}},
			TagKeys: []string{"Science"},
		},
		{
			Type: models.QuestionTypeMultipleChoice,
			Text: "Which of the following is a real science?",
			Answers: []models.Answer{
				{Text: "Kinesthetics", Points: 1, Sort: 1},
				{Text: "Zetetics", Points: 0, Sort: 2},
				{Text: "Dianetics", Points: 0, Sort: 3},
				{Text: "Calisthenics", Points: 0, Sort: 4},
			},
			TagKeys: []string{"Science"},
		},
		{
			Text:    "Which country has the only successful program to land a probe on Venus?",
			Answers: []models.Answer{{Text: "Russia", Points: 1}},
			TagKeys: []string{"Science"},
		},
		{
			Text:    "An infection by the variola virus is known as what disease?",
			Answers: []models.Answer{{Text: "Smallpox", Points: 1}},
			TagKeys: []string{"Science"},
		},
		{
			Text:    "What is the name of the disease caused by lyssavirus",
			Answers: []models.Answer{{Text: "Rabies", Points: 1}},
			TagKeys: []string{"Science"},
		},
		{
			Text:    "Who was Time Man of the Year in 1938?",
			Answers: []models.Answer{{Text: "Adolf Hitler", Points: 1}},
			TagKeys: []string{"History"},
		},
		{
			Text:    "Who secretly funded the 1954 movie Animal Farm?",
			Answers: []models.Answer{{Text: "The CIA", Points: 1}},
			TagKeys: []string{"Film"},
		},
		{
			Text:    "The Imitation Game featured Benedict Cumberbatch playing which famous British mathematician and codebreaker?",
			Answers: []models.Answer{{Text: "Alan Turing", Points: 1}},
			TagKeys: []string{"Science", "History", "Film"},
		},
		{
			Text:    "Medieval Italian poet Dante Alegieri is best known for what famous narrative poem?",
			Answers: []models.Answer{{Text: "The Divine Comedy", Points: 1}},
			TagKeys: []string{"History", "Literature"},
		},
		{
			Type: models.QuestionTypeMultipleChoice,
			Text: "Psychopomps are spirits that assist a person during times of …",
			Answers: []models.Answer{
				{Text: "Marriage", Points: 0, Sort: 1},
				{Text: "War", Points: 0, Sort: 2},
				{Text: "Death", Points: 1, Sort: 3},
				{Text: "Birth", Points: 0, Sort: 4},
			},
			TagKeys: []string{"Difficult"},
		},
		{
			Text:    "Stable points of orbit balanced between the gravity of multiple bodies are known as what points?",
			Answers: []models.Answer{{Text: "Lagrange", Points: 1}},
			TagKeys: []string{"Science"},
		},
		{
			Text:    "What sport is played with a shuttlecock?",
			Answers: []models.Answer{{Text: "Badminton", Points: 1}},
			TagKeys: []string{"Science"},
		},
		{
			Text:    "The Australian classic Wake in Fright is mostly set in which fictional country town?",
			Answers: []models.Answer{{Text: "Bundayabba", Points: 1}},
			TagKeys: []string{"Literature"},
		},
		{
			Type: models.QuestionTypeMultipleChoice,
			Text: "This popular New Zealand comic is known as Footrot What?",
			Answers: []models.Answer{
				{Text: "Flats", Points: 1, Sort: 1},
				{Text: "Hills", Points: 0, Sort: 2},
				{Text: "Farm", Points: 0, Sort: 3},
				{Text: "and Friends", Points: 0, Sort: 4},
			},
			TagKeys: []string{"Literature"},
		},
		{
			Type: models.QuestionTypeMultipleChoice,
			Text: "What is the dot over a lowercase i or j called?",
			Answers: []models.Answer{
				{Text: "Jot", Points: 0, Sort: 1},
				{Text: "Pot", Points: 0, Sort: 2},
				{Text: "Tittle", Points: 1, Sort: 3},
				{Text: "Arc", Points: 0, Sort: 4},
				{Text: "Tang", Points: 0, Sort: 5},
			},
		},
		{
			Text:    "What is the name of the double dots above the German ä, ö, ü",
			Answers: []models.Answer{{Text: "Umlaut", Points: 1}},
			TagKeys: []string{"Easy"},
		},
		{

			Text:    "Who is Asterix’ big friend?",
			Answers: []models.Answer{{Text: "Oblix", Points: 1}},
			TagKeys: []string{"Easy", "Literature"},
		},
		{

			Text:    "What is a male diva called?",
			Answers: []models.Answer{{Text: "Divo", Points: 1}},
			TagKeys: []string{"Difficult"},
		},
		{

			Type: models.QuestionTypeMultipleChoice,
			Text: "The spire on the Empire State Building was originally designed for what purpose?",
			Answers: []models.Answer{
				{Text: "To protect against lightning", Points: 0, Sort: 1},
				{Text: "to transmit radio signals", Points: 0, Sort: 2},
				{Text: "to make the building taller", Points: 0, Sort: 3},
				{Text: "to dock airships", Points: 1, Sort: 4},
			},
		},
		{

			Type: models.QuestionTypeMultipleChoice,
			Text: "What country was the band AC/DC formed in?",
			Answers: []models.Answer{
				{Text: "Australia", Points: 1, Sort: 1},
				{Text: "Scotland", Points: 0, Sort: 2},
				{Text: "Canada", Points: 0, Sort: 3},
				{Text: "USA", Points: 0, Sort: 4},
			},
			TagKeys: []string{"Music"},
		},
		{
			Text:    "The Statue of Liberty is in which city?",
			Answers: []models.Answer{{Text: "New York", Points: 1}},
			TagKeys: []string{"Geography", "Easy"},
		},
		{
			Text:    "What year did Siam become Thailand?",
			Answers: []models.Answer{{Text: "1939", Points: 1}},
			TagKeys: []string{"History"},
		},
		{
			Text:    "The former country of Siam is now known as what?",
			Answers: []models.Answer{{Text: "Thailand", Points: 1}},
			TagKeys: []string{"History", "Geography"},
		},
		{
			Text:    "What is the second largest state in the USA?",
			Answers: []models.Answer{{Text: "Texas", Points: 1}},
			TagKeys: []string{"Geography"},
		},
		{

			Type: models.QuestionTypeMultipleChoice,
			Text: "How many skeletons are stored in the Paris Catacombs?",
			Answers: []models.Answer{
				{Text: "Nine hundred", Points: 0, Sort: 1},
				{Text: "12 thousand", Points: 0, Sort: 2},
				{Text: "500,000", Points: 0, Sort: 3},
				{Text: "Six Million", Points: 1, Sort: 4},
			},
		},
		{
			Text:    "On high end brandy or cognacs what does the phrase VSOP stand for?",
			Answers: []models.Answer{{Text: "Very Superior Old Pale", Points: 1}},
			TagKeys: []string{"Difficult"},
		},
		{
			Text:    "What country is home to the Chernobyl power plant?",
			Answers: []models.Answer{{Text: "Ukraine", Points: 1}},
			TagKeys: []string{"History", "Geography"},
		},
		{
			Text:    "Which planet has the most moons?",
			Answers: []models.Answer{{Text: "Saturn", Points: 1}},
			TagKeys: []string{"Science"},
		},
		{
			Type: models.QuestionTypeMultipleChoice,
			Text: "In the Lord of the Rings, the wizard Gandalf is not a human but one of the last of which race?",
			Answers: []models.Answer{
				{Text: "Maiar", Points: 1, Sort: 1},
				{Text: "Eldar", Points: 0, Sort: 2},
				{Text: "Balrog", Points: 0, Sort: 3},
				{Text: "Ainur", Points: 0, Sort: 4},
			},
		},
		{
			Text:    "Who was the first woman to win a Nobel prize?",
			Answers: []models.Answer{{Text: "Marie Curie", Points: 1}},
			TagKeys: []string{"Science", "History"},
		},
		{
			Text:    "Who was the first person to win two Nobel prizes?",
			Answers: []models.Answer{{Text: "Marie Curie", Points: 1}},
			TagKeys: []string{"Science", "History"},
		},
		{
			Text:    "The goal of 9-ball is to pot the 9. What colour is it?",
			Answers: []models.Answer{{Text: "Yellow", Points: 1}},
			TagKeys: []string{"Sports"},
		},
		{
			Text:    "How many balls in a standard game of billiards (excluding the cue ball)?",
			Answers: []models.Answer{{Text: "15", Points: 1}},
			TagKeys: []string{"Sports"},
		},
		{
			Text:    "How many pockets on a standard pool table?",
			Answers: []models.Answer{{Text: "6", Points: 1}},
			TagKeys: []string{"Sports", "Easy"},
		},
		{
			Text:    "Where did 80s DC supervillain Snowflame get his power?",
			Answers: []models.Answer{{Text: "Cocaine", Points: 1}},
			TagKeys: []string{"Literature", "Difficult"},
		},
		{
			Type: models.QuestionTypeMultipleChoice,
			Text: "Which of the following is actually a dinosaur?",
			Answers: []models.Answer{
				{Text: "Dimetrodon", Points: 0, Sort: 1},
				{Text: "Yutyrannus", Points: 1, Sort: 2},
				{Text: "Plesiosaur", Points: 0, Sort: 3},
				{Text: "Pteranodon", Points: 0, Sort: 4},
			},
			TagKeys: []string{"Science"},
		},
		{
			Type: models.QuestionTypeMultipleChoice,
			Text: "Which of the following is actually a dinosaur?",
			Answers: []models.Answer{
				{Text: "Dimetrodon", Points: 0, Sort: 1},
				{Text: "Plesiosaur", Points: 0, Sort: 2},
				{Text: "Cassowary", Points: 1, Sort: 3},
				{Text: "Mastodon", Points: 0, Sort: 4},
			},
			TagKeys: []string{"Science"},
		},
		{
			Text:    "How many tentacles does a squid have?",
			Answers: []models.Answer{{Text: "2", Points: 1}},
			TagKeys: []string{"Science", "Nature"},
		},
		{
			Text:    "Who wrote the novel To Kill a Mockingbird?",
			Answers: []models.Answer{{Text: "Harper Lee", Points: 1}},
			TagKeys: []string{"Literature"},
		},
		{
			Text:    "How many children does Elon Musk have with singer Grimes?",
			Answers: []models.Answer{{Text: "2", Points: 1}},
		},
		{
			Text:    "The nuclear bombs dropped on Hiroshima and Nagasaki were named Little Boy and…?",
			Answers: []models.Answer{{Text: "Fat Man", Points: 1}},
			TagKeys: []string{"History"},
		},
		{
			Text:    "What was the name of the plane that dropped a nuclear bomb on Hiroshima?",
			Answers: []models.Answer{{Text: "Enola Gay", Points: 1}},
			TagKeys: []string{"History"},
		},
		{
			Text:    "What is fast food chain Burger King called in Australia?",
			Answers: []models.Answer{{Text: "Hungry Jacks", Points: 1}},
		},
		{
			Type: models.QuestionTypeMultipleChoice,
			Text: "In what year was the original iPhone released?",
			Answers: []models.Answer{
				{Text: "2005", Points: 0, Sort: 1},
				{Text: "2007", Points: 1, Sort: 2},
				{Text: "2009", Points: 0, Sort: 3},
				{Text: "2010", Points: 0, Sort: 4},
				{Text: "2012", Points: 0, Sort: 4},
			},
			TagKeys: []string{"Science"},
		},
		{
			Text:    "How many days did the government of Elizabeth Truss run?",
			Answers: []models.Answer{{Text: "44", Points: 1}},
			TagKeys: []string{"History"},
		},
		{
			Text:    "What year was the Great Fire of London?",
			Answers: []models.Answer{{Text: "1666", Points: 1}},
			TagKeys: []string{"History"},
		},
		{
			Text:    "What year did the Titanic sink?",
			Answers: []models.Answer{{Text: "1912", Points: 1}},
			TagKeys: []string{"History"},
		},
		{
			Text:    "What year and month did the Titanic sink?",
			Answers: []models.Answer{{Text: "April 1912", Points: 1}},
			TagKeys: []string{"History", "Difficult"},
		},
		{
			Type: models.QuestionTypeMultipleCorrect,
			Text: "A point for each Hogwarts House you can name",
			Answers: []models.Answer{
				{Text: "Hufflepuff", Points: 0.5, Sort: 1},
				{Text: "Griffindor", Points: 0.5, Sort: 2},
				{Text: "Slytherin", Points: 0.5, Sort: 3},
				{Text: "Ravenclaw", Points: 0.5, Sort: 4},
			},
			TagKeys: []string{"Literature", "Film", "Easy"},
		},
		{
			Type: models.QuestionTypeMultipleChoice,
			Text: "Which of the following is not a real dinosaur",
			Answers: []models.Answer{
				{Text: "Bambiraptor", Points: 0, Sort: 1},
				{Text: "Technosaurus", Points: 0, Sort: 2},
				{Text: "Erectopus", Points: 0, Sort: 3},
				{Text: "Irritator", Points: 0, Sort: 4},
				{Text: "Pantydraco", Points: 0, Sort: 5},
				{Text: "Kittiosaur", Points: 1, Sort: 6},
			},
			TagKeys: []string{"Science", "Nature"},
		},
		{
			Text:    "What was the name of the team of mostly female assassins in Kill Bill?",
			Answers: []models.Answer{{Text: "Deadly Assassin Viper Squad", Points: 1}},
			TagKeys: []string{"Film"},
		},
		{
			Text:    "The Orange Catholic Bible is a fictional book from which sci-fi series?",
			Answers: []models.Answer{{Text: "Dune", Points: 1}},
			TagKeys: []string{"Film", "Literature"},
		},
		{
			Text:    "What is the full name of the character played by Keanu Reeves in The Matrix?",
			Answers: []models.Answer{{Text: "Thomas Anderson", Points: 1}},
			TagKeys: []string{"Film"},
		},
		{
			Text:    "What is the full birth name of U.S. President Ulysses S Grant?",
			Answers: []models.Answer{{Text: "Hyram Ulysses Grant", Points: 1}},
			TagKeys: []string{"History"},
		},
		{
			Text:    "Disregarding the cue ball, how many balls are in a standard game of 8-Ball?",
			Answers: []models.Answer{{Text: "15", Points: 1}},
			TagKeys: []string{"Sports"},
		},
		{
			Text:    "What is the name of the iconic robot in the 1940 film The Day The Earth Stood Still",
			Answers: []models.Answer{{Text: "Gort", Points: 1}},
			TagKeys: []string{"Film"},
		},
		{
			Text:    "How many keys on a standard piano?",
			Answers: []models.Answer{{Text: "88", Points: 1}},
		},
	}

	return questionsToSeed
}

type SeedSeries struct {
	Name         string
	Description  string
	Location     string
	LocationLink string
	Events       []models.Event
}

func GetSeries() []SeedSeries {
	eventDate1 := time.Now().AddDate(0, 0, 7)
	eventDate2 := time.Now().AddDate(0, 0, 14)
	eventDate3 := time.Now().AddDate(0, 0, 21)

	return []SeedSeries{
		{
			Name:         "Sportsman Tuesday Trivia",
			Description:  "Trivia every Tuesday night from 8pm at Sportsman Bar, Sukhumvit Soi 13",
			Location:     "Sportsman Bar",
			LocationLink: "https://maps.app.goo.gl/qAmbTM3vCeVPsjLg8",
			Events: []models.Event{
				{
					Description: "Tuesday Night Trivia - " + eventDate1.Format("Jan 2"),
					StartTime:   eventDate1,
					Status:      models.EventStatusPublished,
				},
				{
					Description: "Tuesday Night Trivia - " + eventDate2.Format("Jan 2"),
					StartTime:   eventDate2,
					Status:      models.EventStatusPublished,
				},
				{
					Description: "Tuesday Night Trivia - " + eventDate3.Format("Jan 2"),
					StartTime:   eventDate3,
					Status:      models.EventStatusDraft,
				},
			},
		},
	}
}
