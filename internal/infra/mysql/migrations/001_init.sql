SET NAMES utf8mb4;

CREATE TABLE IF NOT EXISTS users (
    id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY COMMENT '用户ID',
    username      VARCHAR(64)     NOT NULL COMMENT '用户名，唯一',
    email         VARCHAR(128)    NOT NULL COMMENT '邮箱，唯一',
    password_hash VARCHAR(255)    NOT NULL COMMENT '密码哈希',
    role          VARCHAR(16)     NOT NULL DEFAULT 'user' COMMENT '角色：user/admin',
    created_at    DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    updated_at    DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    UNIQUE KEY uk_users_username (username),
    UNIQUE KEY uk_users_email (email)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='用户表';

CREATE TABLE IF NOT EXISTS movies (
    id           BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY COMMENT '电影ID',
    slug         VARCHAR(64)     NOT NULL COMMENT '电影唯一标识（URL slug）',
    title        VARCHAR(128)    NOT NULL COMMENT '电影标题',
    duration_min INT             NOT NULL COMMENT '时长（分钟）',
    rating       VARCHAR(16)     NOT NULL DEFAULT 'PG-13' COMMENT '分级，如 PG-13',
    poster_url   VARCHAR(255)    NOT NULL DEFAULT '' COMMENT '海报图片地址',
    synopsis     TEXT            NOT NULL COMMENT '剧情简介',
    created_at   DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    UNIQUE KEY uk_movies_slug (slug)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='电影表';

CREATE TABLE IF NOT EXISTS halls (
    id            BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY COMMENT '影厅ID',
    name          VARCHAR(64)     NOT NULL COMMENT '影厅名称，唯一',
    rows_count    INT             NOT NULL COMMENT '排数',
    seats_per_row INT             NOT NULL COMMENT '每排座位数',
    total_seats   INT             NOT NULL COMMENT '总座位数',
    created_at    DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    UNIQUE KEY uk_halls_name (name)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='影厅表';

CREATE TABLE IF NOT EXISTS showtimes (
    id              BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY COMMENT '场次ID',
    movie_id        BIGINT UNSIGNED NOT NULL COMMENT '电影ID',
    hall_id         BIGINT UNSIGNED NOT NULL COMMENT '影厅ID',
    start_time      DATETIME(3)     NOT NULL COMMENT '放映开始时间',
    price_cents     BIGINT          NOT NULL COMMENT '票价（分）',
    total_seats     INT             NOT NULL COMMENT '总座位数',
    available_seats INT             NOT NULL COMMENT '剩余可售座位数',
    status          VARCHAR(16)     NOT NULL DEFAULT 'ON_SALE' COMMENT '场次状态：ON_SALE/SOLD_OUT/CANCELLED',
    created_at      DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    updated_at      DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    KEY idx_showtimes_movie_start (movie_id, start_time),
    KEY idx_showtimes_hall (hall_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='放映场次表';

CREATE TABLE IF NOT EXISTS orders (
    id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY COMMENT '订单ID',
    order_no    VARCHAR(64)     NOT NULL COMMENT '订单号',
    user_id     BIGINT UNSIGNED NOT NULL COMMENT '用户ID',
    showtime_id BIGINT UNSIGNED NOT NULL COMMENT '场次ID',
    seat_count  INT             NOT NULL COMMENT '购票座位数',
    total_cents BIGINT          NOT NULL COMMENT '订单总金额（分）',
    status      VARCHAR(16)     NOT NULL DEFAULT 'PENDING' COMMENT '订单状态：PENDING/PAID/CANCELLED',
    expire_at   DATETIME(3)     NOT NULL COMMENT '支付过期时间',
    paid_at     DATETIME(3)     NULL COMMENT '支付时间，未支付为 NULL',
    created_at  DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    updated_at  DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3) COMMENT '更新时间',
    UNIQUE KEY uk_orders_order_no (order_no),
    KEY idx_orders_user_id (user_id, id DESC),
    KEY idx_orders_status_expire (status, expire_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='订单表';

CREATE TABLE IF NOT EXISTS order_seats (
    id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY COMMENT '订单座位记录ID',
    order_no    VARCHAR(64)     NOT NULL COMMENT '订单号',
    showtime_id BIGINT UNSIGNED NOT NULL COMMENT '场次ID',
    seat_id     VARCHAR(16)     NOT NULL COMMENT '座位编号，如 A1',
    status      VARCHAR(16)     NOT NULL DEFAULT 'HELD' COMMENT '座位状态：HELD/BOOKED/RELEASED',
    created_at  DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    KEY idx_order_seats_order_no (order_no),
    KEY idx_order_seats_showtime_seat (showtime_id, seat_id, status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='订单座位表';

CREATE TABLE IF NOT EXISTS payment_records (
    id          BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY COMMENT '支付记录ID',
    order_no    VARCHAR(64)     NOT NULL COMMENT '订单号',
    trade_no    VARCHAR(64)     NOT NULL COMMENT '支付流水号，唯一',
    amount      BIGINT          NOT NULL COMMENT '支付金额（分）',
    channel     VARCHAR(32)     NOT NULL DEFAULT 'mock_pay' COMMENT '支付渠道，如 mock_pay',
    status      VARCHAR(16)     NOT NULL DEFAULT 'SUCCESS' COMMENT '支付状态：SUCCESS/FAILED',
    created_at  DATETIME(3)     NOT NULL DEFAULT CURRENT_TIMESTAMP(3) COMMENT '创建时间',
    UNIQUE KEY uk_payment_trade_no (trade_no),
    KEY idx_payment_order_no (order_no)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COMMENT='支付记录表';
