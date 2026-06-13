package rss

var FeedMap = map[string]map[string]map[string]string{
	"verge": {
		"tech": {
			"android":   "https://www.theverge.com/rss/android/index.xml",
			"apple":     "https://www.theverge.com/rss/apple/index.xml",
			"google":    "https://www.theverge.com/rss/google/index.xml",
			"microsoft": "https://www.theverge.com/rss/microsoft/index.xml",
			"general":   "https://www.theverge.com/rss/tech/index.xml",
		},
		"entertainment": {
			"film":      "https://www.theverge.com/rss/film/index.xml",
			"streaming": "https://www.theverge.com/rss/streaming/index.xml",
		},
		"science": {
			"general": "https://www.theverge.com/rss/science/index.xml",
			"space":   "https://www.theverge.com/rss/space/index.xml",
		},
		"business": {
			"tesla":   "https://www.theverge.com/rss/tesla/index.xml",
			"elon":    "https://www.theverge.com/rss/elon-musk/index.xml",
			"general": "https://www.theverge.com/rss/business/index.xml",
		},
	},
	"hn": {
		"tech": {
			"latest":    "https://hnrss.org/newest",
			"frontpage": "https://hnrss.org/frontpage",
		},
		"career": {
			"jobs": "https://hnrss.org/jobs",
		},
	},
	"xda": {
		"news": {
			"general": "https://www.xda-developers.com/feed/",
			"latest":  "https://www.xda-developers.com/feed/news/",
		},
		"hardware": {
			"general": "https://www.xda-developers.com/feed/category/pc-hardware/",
			"cpu":     "https://www.xda-developers.com/feed/processor/",
			"storage": "https://www.xda-developers.com/feed/storage/",
			"monitor": "https://www.xda-developers.com/feed/monitor/",
			"input":   "https://www.xda-developers.com/feed/input-device/",
		},
		"software": {
			"general":      "https://www.xda-developers.com/feed/software-and-services/",
			"productivity": "https://www.xda-developers.com/feed/productivity/",
			"self_hosting": "https://www.xda-developers.com/feed/self-hosting/",
			"home_lab":     "https://www.xda-developers.com/feed/home-lab/",
		},
		"systems": {
			"windows": "https://www.xda-developers.com/feed/windows/",
			"linux":   "https://www.xda-developers.com/feed/category/linux-hub/",
			"macos":   "https://www.xda-developers.com/feed/category/macos/",
		},
		"devices": {
			"general":  "https://www.xda-developers.com/feed/devices/",
			"sbc":      "https://www.xda-developers.com/feed/single-board-computers/",
			"laptops":  "https://www.xda-developers.com/feed/laptops/",
			"handheld": "https://www.xda-developers.com/feed/gaming-handhelds/",
			"prebuilt": "https://www.xda-developers.com/feed/prebuilt-pc/",
		},
		"network": {
			"networking": "https://www.xda-developers.com/feed/networking/",
			"smart_home": "https://www.xda-developers.com/feed/smart-home/",
		},
		"entertainment": {
			"general": "https://www.xda-developers.com/feed/entertainment/",
			"segment": "https://www.xda-developers.com/feed/entertainment-segment/",
			"gaming":  "https://www.xda-developers.com/feed/gaming/",
			"tv":      "https://www.xda-developers.com/feed/tv/",
		},
	},
	"howtogeek": {
		"general": {
			"general": "https://www.howtogeek.com/feed/",
			"news":    "https://www.howtogeek.com/feed/news/",
		},
		"systems": {
			"desktop": "https://www.howtogeek.com/feed/category/desktop/",
			"windows": "https://www.howtogeek.com/feed/category/windows/",
			"mac":     "https://www.howtogeek.com/feed/category/mac/",
			"linux":   "https://www.howtogeek.com/feed/category/linux/",
		},
		"mobile": {
			"android": "https://www.howtogeek.com/feed/category/android/",
			"ios":     "https://www.howtogeek.com/feed/category/ios/",
			"general": "https://www.howtogeek.com/feed/category/mobile/",
		},
		"hardware": {
			"general":    "https://www.howtogeek.com/feed/category/hardware/",
			"smart_home": "https://www.howtogeek.com/feed/category/smart-home/",
		},
		"buying": {
			"deals":   "https://www.howtogeek.com/feed/tag/deals/",
			"guides":  "https://www.howtogeek.com/feed/buying-guides/",
			"reviews": "https://www.howtogeek.com/feed/category/product-reviews/",
		},
		"companies": {
			"microsoft": "https://www.howtogeek.com/feed/category/microsoft/",
			"google":    "https://www.howtogeek.com/feed/tag/google/",
		},
		"security": {
			"cybersecurity": "https://www.howtogeek.com/feed/category/cybersecurity/",
		},
		"web": {
			"general": "https://www.howtogeek.com/feed/category/web/",
		},
		"entertainment": {
			"streaming":   "https://www.howtogeek.com/feed/category/streaming/",
			"video_games": "https://www.howtogeek.com/feed/category/video-games/",
		},
		"science": {
			"space":        "https://www.howtogeek.com/feed/category/space/",
			"cutting_edge": "https://www.howtogeek.com/feed/category/cutting-edge/",
		},
		"lifestyle": {
			"hobbies":    "https://www.howtogeek.com/feed/category/hobbies/",
			"automotive": "https://www.howtogeek.com/feed/category/automotive/",
		},
		"dev": {
			"programming": "https://www.howtogeek.com/feed/category/programming/",
		},
	},
	"indian_express": {
		"news": {
			"latest":    "https://indianexpress.com/feed/",
			"india":     "https://indianexpress.com/section/india/feed/",
			"world":     "https://indianexpress.com/section/world/feed/",
			"politics":  "https://indianexpress.com/section/politics/feed/",
			"explained": "https://indianexpress.com/section/explained/feed/",
			"opinion":   "https://indianexpress.com/section/opinion/feed/",
		},
		"business": {
			"general": "https://indianexpress.com/section/business/feed/",
		},
		"sports": {
			"general": "https://indianexpress.com/section/sports/feed/",
		},
		"entertainment": {
			"general": "https://indianexpress.com/section/entertainment/feed/",
		},
		"lifestyle": {
			"general": "https://indianexpress.com/section/lifestyle/feed/",
		},
		"technology": {
			"general": "https://indianexpress.com/section/technology/feed/",
		},
		"cities": {
			"general": "https://indianexpress.com/section/cities/feed/",
		},
	},
	"indian_news": {
		"national": {
			"the_hindu":       "https://www.thehindu.com/news/national/feeder/default.rss",
			"ndtv":            "https://feeds.feedburner.com/NDTV-LatestNews",
			"hindustan_times": "https://www.hindustantimes.com/feeds/rss/topnews/rssfeed.xml",
			"times_of_india":  "https://timesofindia.indiatimes.com/rssfeedstopstories.cms",
			"india_today":     "https://www.indiatoday.in/rss/1206578",
			"abp_live":        "https://news.abplive.com/home/feed",
			"india_tv":        "https://www.indiatvnews.com/rssnews/topstory.xml",
			"dna_india":       "https://www.dnaindia.com/feeds/india.xml",
		},
		"specialized": {
			"scroll":    "https://feeds.feedburner.com/ScrollinArticles.rss",
			"frontline": "https://frontline.thehindu.com/feeder/default.rss",
		},
		"business": {
			"livemint":      "https://www.livemint.com/rss/news",
			"business_line": "https://www.thehindubusinessline.com/feeder/default.rss",
		},
	},
}
