CREATE TABLE posts (
  id UUID PRIMARY KEY,
  nome VARCHAR(255) NOT NULL,
  descricao TEXT NOT NULL,
  criador UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  comunidade_id UUID NOT NULL REFERENCES communities(id) ON DELETE CASCADE,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_posts_comunidade ON posts(comunidade_id);
CREATE INDEX idx_posts_criador ON posts(criador);
