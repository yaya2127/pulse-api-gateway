package auth

type JWKSFallbackProvider struct {
	staticKeys map[string][]byte
}

func NewJWKSFallbackProvider() *JWKSFallbackProvider {
	return &JWKSFallbackProvider{
		staticKeys: make(map[string][]byte),
	}
}

func (p *JWKSFallbackProvider) RegisterFallback(kid string, pubKey []byte) {
	p.staticKeys[kid] = pubKey
}
