-- Rastreia se o estoque dos produtos de uma venda já foi baixado, para que a
-- baixa não seja feita (ou desfeita) mais de uma vez quando o status da venda
-- alterna entre "completed" e outros valores (ex: completed -> cancelled -> completed).
ALTER TABLE sales ADD COLUMN stock_deducted_at DATETIME NULL;
