-- Sample data for development. Fixed IDs make it safe to run again:
-- rows that already exist are left as they are.
INSERT INTO authors (id, name) VALUES
    ('a0000000-0000-4000-8000-000000000001', 'Tô Hoài'),
    ('a0000000-0000-4000-8000-000000000002', 'Nguyễn Nhật Ánh'),
    ('a0000000-0000-4000-8000-000000000003', 'Paulo Coelho'),
    ('a0000000-0000-4000-8000-000000000004', 'Robert C. Martin')
ON CONFLICT DO NOTHING;

INSERT INTO publishers (id, name) VALUES
    ('b0000000-0000-4000-8000-000000000001', 'NXB Kim Đồng'),
    ('b0000000-0000-4000-8000-000000000002', 'NXB Trẻ'),
    ('b0000000-0000-4000-8000-000000000003', 'NXB Hội Nhà Văn'),
    ('b0000000-0000-4000-8000-000000000004', 'Prentice Hall')
ON CONFLICT DO NOTHING;

INSERT INTO categories (name) VALUES ('Thiếu nhi'), ('Văn học'), ('Lập trình')
ON CONFLICT DO NOTHING;

-- Category names are unique and may already exist under another ID, so books look them up by name.
-- One book is out of stock and one has a single copy left, to try those cases by hand.
INSERT INTO books (id, title, price, stock, author_id, publisher_id, category_id)
SELECT b.id::uuid, b.title, b.price, b.stock, b.author_id::uuid, b.publisher_id::uuid, c.id
FROM (VALUES
    ('c0000000-0000-4000-8000-000000000001', 'Dế Mèn phiêu lưu ký', 50000, 20, 'a0000000-0000-4000-8000-000000000001', 'b0000000-0000-4000-8000-000000000001', 'Thiếu nhi'),
    ('c0000000-0000-4000-8000-000000000002', 'Tôi thấy hoa vàng trên cỏ xanh', 125000, 15, 'a0000000-0000-4000-8000-000000000002', 'b0000000-0000-4000-8000-000000000002', 'Văn học'),
    ('c0000000-0000-4000-8000-000000000003', 'Mắt biếc', 110000, 1, 'a0000000-0000-4000-8000-000000000002', 'b0000000-0000-4000-8000-000000000002', 'Văn học'),
    ('c0000000-0000-4000-8000-000000000004', 'Nhà giả kim', 79000, 0, 'a0000000-0000-4000-8000-000000000003', 'b0000000-0000-4000-8000-000000000003', 'Văn học'),
    ('c0000000-0000-4000-8000-000000000005', 'Clean Code', 450000, 8, 'a0000000-0000-4000-8000-000000000004', 'b0000000-0000-4000-8000-000000000004', 'Lập trình')
) AS b (id, title, price, stock, author_id, publisher_id, category)
JOIN categories c ON c.name = b.category
ON CONFLICT DO NOTHING;
