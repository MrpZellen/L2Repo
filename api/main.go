package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func main() {
	router := gin.Default()

	godotenv.Load(".env")

	uri := os.Getenv("DBURL")

	client, _ := mongo.Connect(options.Client().ApplyURI(uri))

	coll := client.Database("VideoGameCollector").Collection("games")
	userColl := client.Database("VideoGameCollector").Collection("users")
	offerColl := client.Database("VideoGameCollector").Collection("offers")

	type Game struct {
		Title     string `json:"title" bson:"title"`
		Year      string `json:"year" bson:"year"`
		Genre     string `json:"genre" bson:"genre"`
		Platform  string `json:"platform" bson:"platform"`
		Rating    string `json:"rating" bson:"rating"`
		Owner     string `json:"owner" bson:"owner"`
		Condition string `json:"condition" bson:"condition"`
	}

	type User struct {
		Email         string `json:"email" bson:"email"`
		Password      string `json:"password" bson:"password"`
		Name          string `json:"name" bson:"name"`
		StreetAddress string `json:"streetAddress" bson:"streetAddress"`
	}

	type Offer struct {
		Message       string   `json:"message" bson:"message"`
		Offerer       string   `json:"offerer" bson:"offerer"`
		Offeree       string   `json:"offeree" bson:"offeree"`
		OfferedGames  []string `json:"offeredGames" bson:"offeredGames"`
		RecievedGames []string `json:"recievedGames" bson:"recievedGames"`
	}
	//----------------------
	//|    USER ROUTES     |
	//----------------------

	router.POST("/user", func(c *gin.Context) {
		email := c.PostForm("email")
		password := c.PostForm("password")
		name := c.PostForm("name")
		streetAddress := c.PostForm("streetAddress")

		newUser := User{
			Email:         email,
			Password:      password,
			Name:          name,
			StreetAddress: streetAddress,
		}

		res, err := userColl.InsertOne(context.TODO(), newUser)
		if err != nil {
			log.Fatal(err)
		}

		fmt.Printf("\n Inserted User: \n %s", res.InsertedID)

		c.JSON(201, res)
	})

	router.PATCH("/user/:email", func(c *gin.Context) {
		userEmail := c.Param("email")
		userPass := c.PostForm("oldPassword")

		isValid := checkUser(userColl, userEmail, userPass)

		if !isValid {
			c.JSON(403, "Incorrect User.")
			return
		}

		oldRes := make(map[string]string)
		oldUser := userColl.FindOne(context.TODO(), bson.M{"email": userEmail})
		oldUser.Decode(oldRes)

		if isExistsPatch(c, "newEmail") {
			oldRes["email"] = c.PostForm("newEmail")
		}
		if isExistsPatch(c, "password") {
			oldRes["password"] = c.PostForm("password")
		}
		if isExistsPatch(c, "name") {
			oldRes["name"] = c.PostForm("name")
		}
		if isExistsPatch(c, "streetAddress") {
			oldRes["streetAddress"] = c.PostForm("streetAddress")
		}

		var result User
		res := userColl.FindOneAndUpdate(context.TODO(), bson.M{"email": userEmail}, bson.M{"$set": bson.M{
			"email":         oldRes["email"],
			"password":      oldRes["password"],
			"name":          oldRes["name"],
			"streetAddress": oldRes["streetAddress"],
		}}).Decode(&result)

		fmt.Printf("\n Updated Result: \n %s", res)

		c.JSON(204, result)

	})

	//----------------------
	//|    GAME ROUTES     |
	//----------------------

	//get A game
	router.GET("/games/user/:email", func(c *gin.Context) {
		searchedUser := c.Param("email")

		userEmail := c.DefaultQuery("email", "")
		if userEmail == "" {
			c.JSON(403, gin.H{"error": "please specify your email. If not registered, use /POST /user."})
			return
		}
		userPass := c.DefaultQuery("password", "")
		if userPass == "" {
			c.JSON(403, gin.H{"error": "please specify your password."})
			return
		}

		isValid := checkUser(userColl, userEmail, userPass)

		if !isValid {
			c.JSON(403, "Incorrect User.")
			return
		}

		results := make(map[string]string)
		res, err := coll.Find(context.TODO(), bson.M{"owner": searchedUser})
		if err != nil {
			log.Fatal(err)
		}
		res.Decode(results)

		fmt.Printf("\n Retrived Results: \n %s", results)

		c.JSON(200, results)
	})

	//get a game by game title
	router.GET("/games/title/:title", func(c *gin.Context) {
		searchedTitle := c.Param("title")

		userEmail := c.DefaultQuery("email", "")
		if userEmail == "" {
			c.JSON(403, gin.H{"error": "please specify your email. If not registered, use /POST /user."})
			return
		}
		userPass := c.DefaultQuery("password", "")
		if userPass == "" {
			c.JSON(403, gin.H{"error": "please specify your password."})
			return
		}

		isValid := checkUser(userColl, userEmail, userPass)

		if !isValid {
			c.JSON(403, "Incorrect User.")
			return
		}

		results := make(map[string]string)
		res, err := coll.Find(context.TODO(), bson.M{"title": searchedTitle})
		if err != nil {
			log.Fatal(err)
		}
		res.Decode(results)

		fmt.Printf("\n Retrived Results: \n %s", results)

		c.JSON(201, results)
	})

	// Make A Game Route, /games
	router.POST("/games", func(c *gin.Context) {
		title := c.PostForm("title")
		year := c.PostForm("year")
		genre := c.PostForm("genre")
		platform := c.PostForm("platform")
		rating := c.PostForm("rating")
		condition := c.PostForm("condition")

		userEmail := c.PostForm("email")
		if userEmail == "" {
			c.JSON(403, gin.H{"error": "please specify your email. If not registered, use /POST /user."})
			return
		}
		userPass := c.PostForm("password")
		if userPass == "" {
			c.JSON(403, gin.H{"error": "please specify your password."})
			return
		}

		isValid := checkUser(userColl, userEmail, userPass)

		if !isValid {
			c.JSON(403, "Incorrect User.")
			return
		}

		newGame := Game{
			Title:     title,
			Year:      year,
			Genre:     genre,
			Platform:  platform,
			Rating:    rating,
			Owner:     userEmail,
			Condition: condition,
		}

		res, err := coll.InsertOne(context.TODO(), newGame)
		if err != nil {
			log.Fatal(err)
		}

		fmt.Printf("\n Inserted Result: \n %s", res.InsertedID)

		c.JSON(201, res)
	})

	// Full Shift A Game, /games/{gameId}
	router.PUT("/games/:gameId", func(c *gin.Context) {
		gameId := c.Param("gameId")
		gid, _ := primitive.ObjectIDFromHex(gameId)
		title := c.PostForm("title")
		year := c.PostForm("year")
		genre := c.PostForm("genre")
		platform := c.PostForm("platform")
		rating, _ := strconv.ParseFloat(c.PostForm("rating"), 32)
		fmt.Printf(title, year, genre, platform, rating)

		condition := c.PostForm("condition")

		userEmail := c.PostForm("email")
		if userEmail == "" {
			c.JSON(403, gin.H{"error": "please specify your email. If not registered, use /POST /user."})
			return
		}
		userPass := c.PostForm("password")
		if userPass == "" {
			c.JSON(403, gin.H{"error": "please specify your password."})
			return
		}

		isValid := checkUser(userColl, userEmail, userPass)

		if !isValid {
			c.JSON(403, "Incorrect User.")
			return
		}

		var result Game
		res := coll.FindOneAndUpdate(context.TODO(), bson.M{"_id": gid}, bson.M{"$set": bson.M{
			"title":     title,
			"year":      year,
			"genre":     genre,
			"platform":  platform,
			"rating":    float32(rating),
			"owner":     userEmail,
			"condition": condition,
		}}).Decode(&result)

		fmt.Printf("\n Updated Result: \n %s", res)

		c.JSON(204, result)
	})

	// Part Shift A Game, /games/{gameId}
	router.PATCH("/games/:gameId", func(c *gin.Context) {
		gameId := c.Param("gameId")
		gid, _ := primitive.ObjectIDFromHex(gameId)

		userEmail := c.PostForm("email")
		if userEmail == "" {
			c.JSON(403, gin.H{"error": "please specify your email. If not registered, use /POST /user."})
			return
		}
		userPass := c.PostForm("password")
		if userPass == "" {
			c.JSON(403, gin.H{"error": "please specify your password."})
			return
		}

		isValid := checkUser(userColl, userEmail, userPass)

		if !isValid {
			c.JSON(403, "Incorrect User.")
			return
		}

		oldRes := make(map[string]string)
		oldGame := coll.FindOne(context.TODO(), bson.M{"_id": gid})
		oldGame.Decode(oldRes)

		if isExistsPatch(c, "title") {
			oldRes["title"] = c.PostForm("title")
		}
		if isExistsPatch(c, "year") {
			oldRes["year"] = c.PostForm("year")
		}
		if isExistsPatch(c, "genre") {
			oldRes["genre"] = c.PostForm("genre")
		}
		if isExistsPatch(c, "platform") {
			oldRes["platform"] = c.PostForm("platform")
		}
		if isExistsPatch(c, "rating") {
			oldRes["rating"] = c.PostForm("rating")
		}
		if isExistsPatch(c, "owner") {
			oldRes["owner"] = c.PostForm("owner")
		}
		if isExistsPatch(c, "condition") {
			oldRes["condition"] = c.PostForm("condition")
		}

		var result Game
		res := coll.FindOneAndUpdate(context.TODO(), bson.M{"_id": gid}, bson.M{"$set": bson.M{
			"title":     oldRes["title"],
			"year":      oldRes["year"],
			"genre":     oldRes["genre"],
			"platform":  oldRes["platform"],
			"rating":    oldRes["rating"],
			"owner":     oldRes["owner"],
			"condition": oldRes["condition"],
		}}).Decode(&result)

		fmt.Printf("\n Updated Result: \n %s", res)

		c.JSON(204, result)
	})

	// Remove A Game, /games/{gameId}
	router.DELETE("/games/:gameId", func(c *gin.Context) {
		gameId := c.Param("gameId")
		gid, _ := primitive.ObjectIDFromHex(gameId)

		userEmail := c.PostForm("email")
		if userEmail == "" {
			c.JSON(403, gin.H{"error": "please specify your email. If not registered, use /POST /user."})
			return
		}
		userPass := c.PostForm("password")
		if userPass == "" {
			c.JSON(403, gin.H{"error": "please specify your password."})
			return
		}

		isValid := checkUser(userColl, userEmail, userPass)

		if !isValid {
			c.JSON(403, "Incorrect User.")
			return
		}

		var result Game
		coll.FindOneAndDelete(context.TODO(), gid)

		fmt.Printf("\n Deleted Result: \n %s", gameId)

		c.JSON(200, result)
	})

	// NOTABOXNOTABOXNOTABOXNOTABOXNOTABOX
	// |      New Trade Routes           |
	// NOTABOXNOTABOXNOTABOXNOTABOXNOTABOX

	router.GET("/offers/incoming", func(c *gin.Context) {

		userEmail := c.DefaultQuery("email", "")
		if userEmail == "" {
			c.JSON(403, gin.H{"error": "please specify your email. If not registered, use /POST /user."})
			return
		}
		userPass := c.DefaultQuery("password", "")
		if userPass == "" {
			c.JSON(403, gin.H{"error": "please specify your password."})
			return
		}

		isValid := checkUser(userColl, userEmail, userPass)

		if !isValid {
			c.JSON(403, "Incorrect User.")
			return
		}

		results := make(map[string]string)
		res, err := offerColl.Find(context.TODO(), bson.M{"offeree": userEmail})
		if err != nil {
			log.Fatal(err)
		}
		res.Decode(results)

		fmt.Printf("\n Retrived Results: \n %s", results)

		c.JSON(201, results)
	})

	router.GET("/offers/outgoing", func(c *gin.Context) {

		userEmail := c.DefaultQuery("email", "")
		if userEmail == "" {
			c.JSON(403, gin.H{"error": "please specify your email. If not registered, use /POST /user."})
			return
		}
		userPass := c.DefaultQuery("password", "")
		if userPass == "" {
			c.JSON(403, gin.H{"error": "please specify your password."})
			return
		}

		isValid := checkUser(userColl, userEmail, userPass)

		if !isValid {
			c.JSON(403, "Incorrect User.")
			return
		}

		results := make(map[string]string)
		res, err := offerColl.Find(context.TODO(), bson.M{"offerer": userEmail})
		if err != nil {
			log.Fatal(err)
		}
		res.Decode(results)

		fmt.Printf("\n Retrived Results: \n %s", results)

		c.JSON(201, results)
	})

	router.DELETE("/offers/:offerID", func(c *gin.Context) {
		offerId := c.Param("offerID")
		oid, _ := primitive.ObjectIDFromHex(offerId)

		userEmail := c.PostForm("email")
		if userEmail == "" {
			c.JSON(403, gin.H{"error": "please specify your email. If not registered, use /POST /user."})
			return
		}
		userPass := c.PostForm("password")
		if userPass == "" {
			c.JSON(403, gin.H{"error": "please specify your password."})
			return
		}

		isValid := checkUser(userColl, userEmail, userPass)

		if !isValid {
			c.JSON(403, "Incorrect User.")
			return
		}

		var result Offer
		res := offerColl.FindOne(context.TODO(), oid)
		res.Decode(result)

		if result.Offerer != userEmail {
			c.JSON(403, "Only the initiator of the offer may delete this.")
		}

		offerColl.FindOneAndDelete(context.TODO(), oid)

		fmt.Printf("\n Deleted Result: \n %s", offerId)

		c.JSON(200, result)
	})

	router.POST("/offer", func(c *gin.Context) {
		userEmail := c.PostForm("email")
		if userEmail == "" {
			c.JSON(403, gin.H{"error": "please specify your email. If not registered, use /POST /user."})
			return
		}
		userPass := c.PostForm("password")
		if userPass == "" {
			c.JSON(403, gin.H{"error": "please specify your password."})
			return
		}

		isValid := checkUser(userColl, userEmail, userPass)

		if !isValid {
			c.JSON(403, "Incorrect User.")
			return
		}
		offeree := c.PostForm("offeree")
		message := c.PostForm("message")
		var gamesOffered, gamesRecieved []string
		for _, value := range c.PostFormArray("gamesOffered") {
			gamesOffered = append(gamesOffered, string(value))
		}
		for _, value := range c.PostFormArray("gamesRecieved") {
			gamesRecieved = append(gamesRecieved, string(value))
		}

		newOffer := Offer{
			Offerer:       userEmail,
			Offeree:       offeree,
			Message:       message,
			OfferedGames:  gamesOffered,
			RecievedGames: gamesRecieved,
		}
		res, err := offerColl.InsertOne(context.TODO(), newOffer)
		if err != nil {
			log.Fatal(err)
		}

		c.JSON(200, res.InsertedID)
	})
	//accept or decline
	router.POST("/offers/:offerID", func(c *gin.Context) {
		offerId := c.Param("offerID")
		oid, _ := primitive.ObjectIDFromHex(offerId)
		userEmail := c.PostForm("email")
		if userEmail == "" {
			c.JSON(403, gin.H{"error": "please specify your email. If not registered, use /POST /user."})
			return
		}
		userPass := c.PostForm("password")
		if userPass == "" {
			c.JSON(403, gin.H{"error": "please specify your password."})
			return
		}

		isValid := checkUser(userColl, userEmail, userPass)

		if !isValid {
			c.JSON(403, "Incorrect User.")
			return
		}
		accepted := c.PostForm("accepted")
		res, err := strconv.ParseBool(accepted)
		if err != nil {
			c.JSON(403, gin.H{"error": "you must submit true or false, true to accept, false to deny."})
		}

		if res {
			var offered Offer
			offerColl.FindOne(context.TODO(), bson.M{"_id": oid}).Decode(offered)
			for _, game := range offered.OfferedGames {
				coll.FindOneAndUpdate(context.TODO(), bson.M{"title": game}, bson.M{"$set": bson.M{"owner": offered.Offeree}})
			}
			for _, game := range offered.RecievedGames {
				coll.FindOneAndUpdate(context.TODO(), bson.M{"title": game}, bson.M{"$set": bson.M{"owner": offered.Offerer}})
			}
		}
		//then kill the offer
		isDone := offerColl.FindOneAndDelete(context.TODO(), bson.M{"_id": oid}).Acknowledged

		c.JSON(200, isDone)

	})
	router.PATCH("/offers/:offerID", func(c *gin.Context) {
		offerId := c.Param("offerID")
		oid, _ := primitive.ObjectIDFromHex(offerId)
		userEmail := c.PostForm("email")
		if userEmail == "" {
			c.JSON(403, gin.H{"error": "please specify your email. If not registered, use /POST /user."})
			return
		}
		userPass := c.PostForm("password")
		if userPass == "" {
			c.JSON(403, gin.H{"error": "please specify your password."})
			return
		}

		isValid := checkUser(userColl, userEmail, userPass)

		if !isValid {
			c.JSON(403, "Incorrect User.")
			return
		}
		var theOffer Offer
		off := offerColl.FindOne(context.TODO(), bson.M{"_id": oid})
		off.Decode(theOffer)

		if theOffer.Offerer != userEmail {
			c.JSON(403, "you are not the user behind this offer.")
		} else {
			if isExistsPatch(c, "offeree") {
				theOffer.Offeree = c.PostForm("offeree")
			}
			if isExistsPatch(c, "message") {
				theOffer.Message = c.PostForm("message")
			}
			if isExistsPatch(c, "gamesOffered") {
				for _, value := range c.PostForm("gamesOffered") {
					theOffer.OfferedGames = append(theOffer.OfferedGames, string(value))
				}
			}
			if isExistsPatch(c, "gamesRecieved") {
				for _, value := range c.PostForm("gamesRecieved") {
					theOffer.RecievedGames = append(theOffer.RecievedGames, string(value))
				}
			}
			off = offerColl.FindOneAndUpdate(context.TODO(), bson.M{"_id": oid}, bson.M{"$set": bson.M{
				"offeree":       theOffer.Offeree,
				"message":       theOffer.Message,
				"gamesOffered":  theOffer.OfferedGames,
				"gamesRecieved": theOffer.RecievedGames,
			}})

			c.JSON(204, off)
		}
	})

	router.Run(":3030")
}

func isExistsPatch(c *gin.Context, valueItem string) bool {
	if value, exists := c.GetPostForm(valueItem); exists {
		fmt.Printf("Value exists: %s\n", value)
		return true
	} else {
		fmt.Println("Value does not exist")
		return false
	}
}

func checkUser(coll *mongo.Collection, userEmail string, userPass string) bool {
	type User struct {
		Email         string `json:"email" bson:"email"`
		Password      string `json:"password" bson:"password"`
		Name          string `json:"name" bson:"name"`
		StreetAddress string `json:"streetAddress" bson:"streetAddress"`
	}
	var retrievedUser User

	user := coll.FindOne(context.TODO(), bson.M{"email": userEmail})
	user.Decode(&retrievedUser)
	fmt.Printf("User is: %s", retrievedUser)

	if retrievedUser.Password != userPass {
		return false
	}

	return true
}

//-------------------------------------------
//|     Hello There coach Josh Arbon,       |
//|   This box has been made just 4u :)     |
//-------------------------------------------
