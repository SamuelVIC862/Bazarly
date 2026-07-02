CREATE TABLE communities (
  id UUID PRIMARY KEY,
  nome VARCHAR(255) NOT NULL,
  senha VARCHAR(255) NOT NULL,
  criador UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE community_participants (
  community_id UUID NOT NULL REFERENCES communities(id) ON DELETE CASCADE,
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  PRIMARY KEY (community_id, user_id)
);

CREATE INDEX idx_communities_criador ON communities(criador);
CREATE INDEX idx_communities_nome ON communities(nome);
CREATE INDEX idx_community_participants_user ON community_participants(user_id);
