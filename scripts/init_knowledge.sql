-- 插入测试知识库
INSERT INTO knowledge_bases (name, description, owner_id, created_at, updated_at) 
VALUES ('项目文档', '我的个人项目技术文档', 1, NOW(), NOW());

-- 插入测试文档
INSERT INTO knowledge_documents (title, knowledge_base_id, word_count, chunk_count, created_at, updated_at)
VALUES ('架构设计说明', 1, 200, 1, NOW(), NOW());

-- 注意：向量数据需要通过程序生成，这里先用示例
-- 实际使用时请通过 API 接口上传文档，自动完成向量化 