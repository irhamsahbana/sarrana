CREATE TABLE IF NOT EXISTS question_answers (
  id CHAR(26) PRIMARY KEY,
  parent_id CHAR(26),
  user_id CHAR(26) NOT NULL,
  entity_id CHAR(26) NOT NULL,
  entity_type VARCHAR(255) NOT NULL,
  answer_counter INT DEFAULT 0 NOT NULL,
  message TEXT NOT NULL,
  created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
  updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
  deleted_at TIMESTAMP WITH TIME ZONE,

  FOREIGN KEY (user_id) REFERENCES users(id)
);

ALTER TABLE question_answers
  ADD CONSTRAINT fk_question_answers_parent_id
  FOREIGN KEY (parent_id) REFERENCES question_answers(id);