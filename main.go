package main

import (
	"context"
	"database/sql"
	"encoding/xml"
	"fmt"
	"html"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/Darkthop/Gator/internal/config"
	"github.com/Darkthop/Gator/internal/database"
	"github.com/google/uuid"

	_ "github.com/lib/pq"
)

type state struct {
	cfg *config.Config
	db  *database.Queries
}

type command struct {
	name string
	args []string
}

type commands struct {
	commands map[string]func(*state, command) error
}

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

func (c *commands) run(s *state, cmd command) error {
	f, ok := c.commands[cmd.name]
	if !ok {
		return fmt.Errorf("%s not registered", cmd.name)
	}
	return f(s, cmd)
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.commands[name] = f
}

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("user name required")
	}
	userName := cmd.args[0]
	exists, err := s.db.CheckUserExists(context.Background(), userName)
	if err != nil {
		return fmt.Errorf("failed check if user exists in database: %w", err)
	}
	if !exists {
		return fmt.Errorf("user does not exist")
	}
	err = s.cfg.SetUser(userName)
	if err != nil {
		return fmt.Errorf("failed to set users: %w", err)
	}
	fmt.Println("User " + userName + " has been set")
	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("insufficient arguments")
	}
	name := cmd.args[0]
	// check if user exists
	exists, err := s.db.CheckUserExists(context.Background(), name)
	if err != nil {
		return fmt.Errorf("failed check if user exists in database: %w", err)
	}
	if exists {
		return fmt.Errorf("user already exist")
	}
	// Create user
	user, err := s.db.CreateUser(context.Background(), database.CreateUserParams{ID: uuid.New(), CreatedAt: time.Now(), UpdatedAt: time.Now(), Name: name})
	if err != nil {
		return fmt.Errorf("failed to create user in database: %w", err)
	}
	// Set current user
	err = s.cfg.SetUser(name)
	if err != nil {
		return fmt.Errorf("failed to set user current in config file: %w", err)
	}
	fmt.Printf("user %s was created. ID: %v, CreatedAt: %v, UpdatedAt: %v, Name: %s\n", name, user.ID, user.CreatedAt, user.UpdatedAt, user.Name)
	return nil
}

func handlerResetDB(s *state, cmd command) error {
	err := s.db.ResetUsers(context.Background()) // we are only resetting the users will that be a problem?
	if err != nil {
		return fmt.Errorf("failed to reset database: %w", err)
	}
	err = s.cfg.SetUser("")
	if err != nil {
		return fmt.Errorf("failed to reset current user in config file: %w", err)
	}
	fmt.Println("Database reset successfully")
	return nil
}

func handlerUsers(s *state, cmd command) error {
	users, err := s.db.GetAllUsers(context.Background())
	if err != nil {
		return fmt.Errorf("failed to get users: %w", err)
	}
	for _, user := range users {
		if user.Name == s.cfg.CurrentUserName {
			fmt.Printf("%s (current)\n", user.Name)
			continue
		}
		fmt.Printf("%s\n", user.Name)
	}
	return nil
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil) // why create req with context?
	if err != nil {
		return nil, fmt.Errorf("failed to create request to get feed: %w", err)
	}
	req.Header.Set("User-Agent", "gator")
	res, err := http.DefaultClient.Do(req)
	var feed RSSFeed
	if err != nil {
		return nil, fmt.Errorf("failed to get feed %s: %w", feedURL, err)
	}
	defer res.Body.Close()
	err = xml.NewDecoder(res.Body).Decode(&feed)
	if err != nil {
		return nil, fmt.Errorf("failed to decode feed into xml: %w", err)
	}
	// Super duber messy
	feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
	feed.Channel.Description = html.UnescapeString(feed.Channel.Description)
	for i := range feed.Channel.Item {
		feed.Channel.Item[i].Title = html.UnescapeString(feed.Channel.Item[i].Title)
		feed.Channel.Item[i].Description = html.UnescapeString(feed.Channel.Item[i].Description)
	}

	return &feed, nil
}

// PrettyPrintFeed prints out the RSS Feed channel data and its items cleanly.
func PrettyPrintFeed(feed *RSSFeed) {
	ch := feed.Channel

	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("📡 FEED CHANNEL: %s\n", strings.ToUpper(ch.Title))
	fmt.Println(strings.Repeat("=", 60))
	fmt.Printf("🔗 Link:        %s\n", ch.Link)
	fmt.Printf("📝 Description: %s\n", ch.Description)
	fmt.Printf("📦 Total Items: %d\n", len(ch.Item))
	fmt.Println(strings.Repeat("-", 60))

	if len(ch.Item) == 0 {
		fmt.Println("   (No items found in this feed channel)")
		return
	}

	for i, item := range ch.Item {
		fmt.Printf("[%d] 📄 %s\n", i+1, item.Title)
		if item.PubDate != "" {
			fmt.Printf("    📅 Published: %s\n", item.PubDate)
		}
		fmt.Printf("    🔗 URL:       %s\n", item.Link)

		// Optional: Clean up or truncate description if it's too massive
		desc := strings.TrimSpace(item.Description)
		if len(desc) > 120 {
			desc = desc[:117] + "..."
		}
		if desc != "" {
			fmt.Printf("    ℹ️  Summary:   %s\n", desc)
		}
		fmt.Println()
	}
	fmt.Println(strings.Repeat("=", 60))
}

//func PrettyPrintPost()

func parsePubDate(pubDate string) (time.Time, error) {
	parsedDate, err := time.Parse(time.RFC1123Z, pubDate)
	if err == nil {
		return parsedDate, nil
	}
	parsedDate, err = time.Parse(time.RFC1123, pubDate)
	if err == nil {
		return parsedDate, nil
	}
	parsedDate, err = time.Parse(time.RFC3339, pubDate)
	if err == nil {
		return parsedDate, nil
	}
	return time.Time{}, fmt.Errorf("failed to parse timestring %s: %w", pubDate, err)
}

func scrapeFeeds(s *state) error {
	feed, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return fmt.Errorf("failed to get next feed to fetch: %w", err)
	}
	s.db.MarkFeedFetched(context.Background(), database.MarkFeedFetchedParams{ID: feed.ID, LastFetchedAt: sql.NullTime{Time: time.Now(), Valid: true}})
	feedXML, err := fetchFeed(context.Background(), feed.Url)
	if err != nil {
		return fmt.Errorf("failed to fetch feed: %w", err)
	}
	//PrettyPrintFeed(feedXML)
	for _, post := range feedXML.Channel.Item {
		PubDate, err := parsePubDate(post.PubDate)
		if err != nil {
			return err
		}
		err = s.db.CreatePost(context.Background(), database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			FeedID:      feed.ID,
			Title:       post.Title,
			Description: post.Description,
			Url:         post.Link,
			PublishedAt: PubDate,
		})
		if err != nil {
			log.Printf("Skipping post registration (likely exists): %v", err)
		}
	}
	log.Printf("Successfully scraped feed: %s (%d posts caught)", feed.Name, len(feedXML.Channel.Item))
	return nil
}

func handlerAgg(s *state, cmd command) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("incorrect arguments usage: agg <time_duration> (1s/1h/1m)")
	}
	timeBetweenReqs := cmd.args[0]
	// feed, err := fetchFeed(context.Background(), "https://www.wagslane.dev/index.xml")
	// if err != nil {
	// 	return fmt.Errorf("failed to fetch feed: %w", err)
	// }
	timeDuration, err := time.ParseDuration(timeBetweenReqs)
	if err != nil {
		return fmt.Errorf("failed to parse argument: %w", err)
	}
	ticker := time.Tick(timeDuration)
	for ; ; <-ticker {
		err = scrapeFeeds(s)
		if err != nil {
			log.Printf("Scraping error: %v", err)
			continue // Don't crash out, wait for the next tick!
		}
	}
	//return nil
}

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(s *state, cmd command) error {

	return func(s *state, cmd command) error {
		user, err := getCurrentUser(s)
		if err != nil {
			return fmt.Errorf("user not logged in: %w", err)
		}
		return handler(s, cmd, user)
	}

}

func getCurrentUser(s *state) (database.User, error) {
	var user database.User
	userName := s.cfg.CurrentUserName
	user, err := s.db.GetUser(context.Background(), userName)
	if err != nil {
		return user, fmt.Errorf("failed to get current user info from database: %w", err)
	}
	return user, nil
}

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.args) < 2 {
		return fmt.Errorf("insufficient arguments, provide a name and url")
	}
	feedName, url := cmd.args[0], cmd.args[1]
	userName := user.Name
	feed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{ID: uuid.New(), CreatedAt: time.Now(), UpdatedAt: time.Now(), Name: feedName, Url: url, UserID: user.ID})
	if err != nil {
		return fmt.Errorf("failed to add feed to database: %w", err)
	}
	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{ID: uuid.New(), CreatedAt: time.Now(), UpdatedAt: time.Now(), UserID: user.ID, FeedID: feed.ID})
	if err != nil {
		return fmt.Errorf("failed to create feed follow record for user: %s feed url: %s: %w", userName, url, err)
	}
	fmt.Printf("Feed: %s URL: %s sucessfully added\n", feed.Name, feed.Url)
	return nil
}

func handlerFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("failed to get feeds: %w", err)
	}
	for _, feed := range feeds {
		fmt.Printf("%s %s %s\n", feed.Name, feed.UserName, feed.Url)
	}
	return nil
}

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("insufficient arguments enter url of feed to follow")
	}
	url := cmd.args[0]
	feed, err := s.db.GetFeed(context.Background(), url)
	if err != nil {
		return fmt.Errorf("failed to get feed details with url %s: %w", url, err)
	}

	feedFollowRecord, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{ID: uuid.New(), CreatedAt: time.Now(), UpdatedAt: time.Now(), UserID: user.ID, FeedID: feed.ID})
	if err != nil {
		return fmt.Errorf("failed to create feed follow: %w", err)
	}

	fmt.Printf("%s is now following %s\n", s.cfg.CurrentUserName, feedFollowRecord.FeedName)

	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) != 1 {
		return fmt.Errorf("incorrect arguments")
	}
	feed_url := cmd.args[0]
	feed, err := s.db.GetFeed(context.Background(), feed_url)
	if err != nil {
		return fmt.Errorf("failed to get feed: %w", err)
	}
	err = s.db.DeleteFeedFollowForUser(context.Background(), database.DeleteFeedFollowForUserParams{UserID: user.ID, FeedID: feed.ID})
	if err != nil {
		return fmt.Errorf("failed to delete follow: %w", err)
	}
	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	feeds, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		return fmt.Errorf("failed to get the current user's feed follows: %w", err)
	}
	for _, feed := range feeds {
		fmt.Printf("%s\n", feed)
	}
	return nil
}

func PrettyPrintPost(post database.Post) {
	fmt.Println(strings.Repeat("─", 60))
	fmt.Printf("📝 \033[1m%s\033[0m\n", post.Title) // Bold title using ANSI escape codes
	fmt.Printf("📅 Published: %s\n", post.PublishedAt.Format("2006-01-02 15:04"))
	fmt.Printf("🔗 Link:      %s\n", post.Url)

	desc := strings.TrimSpace(post.Description)
	if desc == "" {
		desc = "(No description preview available)"
	}
	fmt.Printf("\n%s\n", desc)
}

func handlerBrowse(s *state, cmd command) error {
	limit := 2
	if len(cmd.args) == 1 {
		// strconv.Atoi converts string to int (ASCII to Integer)
		val, err := strconv.Atoi(cmd.args[0])
		if err != nil {
			return fmt.Errorf("invalid limit value '%s': must be a number", cmd.args[0])
		}
		limit = val
	}
	posts, err := s.db.GetPostsForUser(context.Background(), int32(limit))
	if err != nil {
		return fmt.Errorf("failed to get posts: %w", err)
	}
	for _, post := range posts {
		PrettyPrintPost(post)
	}
	return nil
}

func registerCommands(cmds commands) {
	cmds.register("login", handlerLogin)
	cmds.register("register", handlerRegister)
	cmds.register("reset", handlerResetDB)
	cmds.register("users", handlerUsers)
	cmds.register("agg", handlerAgg)
	cmds.register("addfeed", middlewareLoggedIn(handlerAddFeed))
	cmds.register("feeds", handlerFeeds)
	cmds.register("follow", middlewareLoggedIn(handlerFollow))
	cmds.register("following", middlewareLoggedIn(handlerFollowing))
	cmds.register("unfollow", middlewareLoggedIn(handlerUnfollow))
	cmds.register("browse", handlerBrowse)
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("failed to read config file: %v", err)
	}
	db, err := sql.Open("postgres", cfg.DBURL)
	dbQueries := database.New(db)
	applicationState := state{cfg: &cfg, db: dbQueries}
	cmds := commands{commands: make(map[string]func(*state, command) error)}
	registerCommands(cmds)
	if len(os.Args) < 2 {
		log.Fatalln("insufficient arguments")
	}
	commandName := os.Args[1]
	var args []string
	if len(os.Args) > 2 {
		args = os.Args[2:]
	}
	err = cmds.run(&applicationState, command{name: commandName, args: args})
	if err != nil {
		log.Fatalf("command execution failed: %v", err)
	}
	//fmt.Printf("Current User: %v Database URL: %v\n", cfg.CurrentUserName, cfg.DBURL)
}
