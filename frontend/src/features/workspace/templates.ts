// templates are the statements that create objects without an editor of
// their own: they open in an SQL tab.
export const templates: Record<string, string> = {
  generator: 'CREATE SEQUENCE NEW_SEQUENCE',
  exception: "CREATE EXCEPTION NEW_EXCEPTION 'Текст сообщения'",
  domain: 'CREATE DOMAIN NEW_DOMAIN AS VARCHAR(100)',
  role: 'CREATE ROLE NEW_ROLE',
  index: 'CREATE INDEX NEW_INDEX ON TABLE_NAME (COLUMN_NAME)',
};
