package str

import "fmt"

func GenerateRandomAvatar(seed string) string {
	return fmt.Sprintf("https://api.dicebear.com/8.x/personas/svg?seed=%s", seed)
}
