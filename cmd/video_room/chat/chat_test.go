package chat

import (
	"encoding/base64"
	"github.com/lestrrat-go/jwx/v2/jwa"
	"github.com/lestrrat-go/jwx/v2/jwt"
	"log"
	"testing"
	"time"
)

/*
        Map<String, Object> user = new HashMap<>(); // 用户信息
        user.put("avatar", "https://meet.freefrom.club/images/avatar.png"); // 用户头像的Url，可自定义
        user.put("name", "test"); // 用户名称/昵称，可自定义
        user.put("id", "1224152344889458690"); // 用户ID，即用户唯一标志符，可自定义
        user.put("meetRoomRole", "1"); // 用户角色：1主持人 2成员，可自定义
        // user.put("email", userVo.getEmail()); // 用户邮箱（可不填写，无实际作用），可自定义

        Map<String, Object> context = new HashMap<>(); // 存放用户信息
        context.put("user", user);

        Map<String, Object> payload = new HashMap<>(); // token中自定义信息
        payload.put("context", context);

        payload.put("room", "36878662955"); // 会议室编号，可以是英文或数字，不区分大小写，可自定义
        payload.put("maxOccupants", 10); // 最大限制人数，可自定义

        SecretKey secretKey = new SecretKeySpec( // 指定key的加密信息
            // base64Key...：BASE64编码后的密钥，便于存储，双方商定好的密钥
            // 此处代码中要用明文密钥，要 decode 解码
            Decoders.BASE64.decode("MTIzZGY0MzU0MzI1c2FmZHNhZmRuYnJlczI0NTQzMWlndWh4Y3ZyeXNkYWdmc2RnZmRnZmRzdmh0cmo="), // 明文密钥 key，当前环境固定值
            SignatureAlgorithm.HS256.getJcaName() // 加密方式
        );


return Jwts.builder().setSubject("meet.freefrom.club") // 视频服务域名（可含端口），当前环境固定值
            .setIssuer("freefrom")// Issuer：业务发起端id-双方商定好的标识符，当前环境固定值
            .setAudience("freefrom_meet")// Audience：视频服务接收端id-双方商定好的标识符，当前环境固定值
            .setExpiration(new Date(System.currentTimeMillis() + 1000 * 60 * 60 * 24)) // 生成的token的有效期：1天，可自定义
            .addClaims(payload) // token封装的信息
            .setHeaderParam("alg", "HS256") // 固定写法
            .setHeaderParam("typ", "JWT") // 固定写法
            .signWith(secretKey, SignatureAlgorithm.HS256).compact();
    }
*/

/*
func TestJwt(t *testing.T) {
	token, err := jwt.NewBuilder().
		Issuer("freefrom").
		Audience([]string{"freefrom_meet"}).
		Subject("meet.freefrom.club").
		Build()
	if err != nil {
		t.Fatal(err)
	}
	t.Log(token)
}
*/

func TestJwt(t *testing.T) {
	// Define user map
	user := map[string]interface{}{
		"avatar":       "https://meet.freefrom.club/images/avatar.png",
		"name":         "test",
		"id":           "1224152344889458690",
		"meetRoomRole": "1",
	}

	// Define context map
	context := map[string]interface{}{
		"user": user,
	}

	// Create a new JWT token object
	token := jwt.New()
	token.Set(jwt.IssuerKey, "freefrom")
	token.Set(jwt.AudienceKey, "freefrom_meet")
	token.Set(jwt.SubjectKey, "meet.freefrom.club")
	token.Set(jwt.ExpirationKey, time.Now().Add(24*time.Hour))
	token.Set("context", context)
	token.Set("room", "36878662955")
	token.Set("maxOccupants", 10)

	// Decode the secret key from base64
	decodedSecret := decodeBase64("MTIzZGY0MzU0MzI1c2FmZHNhZmRuYnJlczI0NTQzMWlndWh4Y3ZyeXNkYWdmc2RnZmRnZmRzdmh0cmo=")

	// Sign the token using HS256 and the decoded secret key
	signedToken, err := jwt.Sign(token, jwt.WithKey(jwa.HS256, decodedSecret))
	if err != nil {
		t.Fatal(err)
	}

	t.Log(string(signedToken))
}

func decodeBase64(encodedString string) []byte {
	decoded, err := base64.StdEncoding.DecodeString(encodedString)
	if err != nil {
		log.Fatalf("failed to decode base64 string: %s", err)
	}
	return decoded
}
