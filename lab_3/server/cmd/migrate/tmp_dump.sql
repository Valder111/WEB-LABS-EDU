-- Adminer 5.4.2 PostgreSQL 18.3 dump

DROP DATABASE IF EXISTS "zgu-isit-invent";
CREATE DATABASE "zgu-isit-invent";
\connect "zgu-isit-invent";

DROP TABLE IF EXISTS "activity_logs";
DROP SEQUENCE IF EXISTS "public".activity_logs_id_seq;
CREATE SEQUENCE "public".activity_logs_id_seq INCREMENT 1 MINVALUE 1 MAXVALUE 9223372036854775807 CACHE 1;

CREATE TABLE "public"."activity_logs" (
    "id" bigint DEFAULT nextval('activity_logs_id_seq') NOT NULL,
    "user_id" bigint,
    "entity_type" character varying(50) NOT NULL,
    "entity_id" bigint NOT NULL,
    "action" character varying(50) NOT NULL,
    "old_values" jsonb,
    "new_values" jsonb,
    "description" text,
    "ip_address" inet,
    "user_agent" text,
    "created_at" timestamptz NOT NULL,
    CONSTRAINT "activity_logs_pkey" PRIMARY KEY ("id"),
    CONSTRAINT "chk_activity_logs_entity_type" CHECK (((entity_type)::text = ANY ((ARRAY['user'::character varying, 'ticket'::character varying, 'equipment_instance'::character varying, 'equipment_model'::character varying, 'location'::character varying])::text[]))),
    CONSTRAINT "chk_activity_logs_action" CHECK (((action)::text = ANY ((ARRAY['create'::character varying, 'update'::character varying, 'delete'::character varying, 'status_change'::character varying, 'assign'::character varying, 'comment'::character varying])::text[])))
)
WITH (oids = false);

CREATE INDEX idx_activity_logs_entity_id ON public.activity_logs USING btree (entity_id);

CREATE INDEX idx_activity_logs_user_id ON public.activity_logs USING btree (user_id);

TRUNCATE "activity_logs";

DROP TABLE IF EXISTS "equipment_categories";
DROP SEQUENCE IF EXISTS "public".equipment_categories_id_seq;
CREATE SEQUENCE "public".equipment_categories_id_seq INCREMENT 1 MINVALUE 1 MAXVALUE 9223372036854775807 START 8 CACHE 1;

CREATE TABLE "public"."equipment_categories" (
    "id" bigint DEFAULT nextval('equipment_categories_id_seq') NOT NULL,
    "name" character varying(100) NOT NULL,
    "parent_id" bigint,
    "description" text,
    "created_at" timestamptz NOT NULL,
    CONSTRAINT "equipment_categories_pkey" PRIMARY KEY ("id")
)
WITH (oids = false);

CREATE UNIQUE INDEX idx_equipment_categories_name ON public.equipment_categories USING btree (name);

TRUNCATE "equipment_categories";
INSERT INTO "equipment_categories" ("id", "name", "parent_id", "description", "created_at") VALUES
(2,	'TEST-Компьютеры',	NULL,	'ПК, ноутбуки, моноблоки',	'2026-04-12 11:57:33.793815+00'),
(3,	'TEST-Периферия',	NULL,	'Мониторы, клавиатуры, мыши',	'2026-04-12 11:57:33.793815+00'),
(4,	'TEST-Проекторы',	NULL,	'Проекторы и экраны',	'2026-04-12 11:57:33.793815+00');

DROP TABLE IF EXISTS "equipment_instances";
DROP SEQUENCE IF EXISTS "public".equipment_instances_id_seq;
CREATE SEQUENCE "public".equipment_instances_id_seq INCREMENT 1 MINVALUE 1 MAXVALUE 9223372036854775807 START 14 CACHE 1;

CREATE TABLE "public"."equipment_instances" (
    "id" bigint DEFAULT nextval('equipment_instances_id_seq') NOT NULL,
    "model_id" bigint NOT NULL,
    "location_id" bigint,
    "status_id" bigint NOT NULL,
    "serial_number" character varying(100),
    "inventory_number" character varying(50),
    "qr_token" uuid DEFAULT uuid_generate_v4() NOT NULL,
    "purchase_date" date,
    "warranty_end_date" date,
    "purchase_price" numeric(12,2),
    "supplier" character varying(200),
    "notes" text,
    "is_active" boolean DEFAULT true NOT NULL,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    "created_by" bigint,
    "updated_by" bigint,
    CONSTRAINT "equipment_instances_pkey" PRIMARY KEY ("id")
)
WITH (oids = false);

CREATE INDEX idx_equipment_instances_updated_by ON public.equipment_instances USING btree (updated_by);

CREATE INDEX idx_equipment_instances_created_by ON public.equipment_instances USING btree (created_by);

CREATE INDEX idx_equipment_instances_is_active ON public.equipment_instances USING btree (is_active);

CREATE UNIQUE INDEX idx_equipment_instances_inventory_number ON public.equipment_instances USING btree (inventory_number);

CREATE INDEX idx_equipment_instances_status_id ON public.equipment_instances USING btree (status_id);

CREATE INDEX idx_equipment_instances_location_id ON public.equipment_instances USING btree (location_id);

CREATE INDEX idx_equipment_instances_model_id ON public.equipment_instances USING btree (model_id);

TRUNCATE "equipment_instances";
INSERT INTO "equipment_instances" ("id", "model_id", "location_id", "status_id", "serial_number", "inventory_number", "qr_token", "purchase_date", "warranty_end_date", "purchase_price", "supplier", "notes", "is_active", "created_at", "updated_at", "created_by", "updated_by") VALUES
(1,	2,	2,	1,	NULL,	'TEST-INV-LATITUDE-1',	'5d667213-7471-4ce6-b2f3-dad4968bac2f',	NULL,	NULL,	NULL,	NULL,	NULL,	'1',	'2026-04-12 12:05:07.838053+00',	'2026-04-12 12:05:07.838053+00',	NULL,	NULL),
(2,	3,	2,	1,	NULL,	'TEST-INV-PROBOOK-1',	'3a89313a-cf1b-4861-be7d-9141aaee65b9',	NULL,	NULL,	NULL,	NULL,	NULL,	'1',	'2026-04-12 12:05:07.838053+00',	'2026-04-12 12:05:07.838053+00',	NULL,	NULL),
(3,	4,	2,	1,	NULL,	'TEST-INV-ULTRAWIDE-1',	'7ccb184b-8347-422e-919b-a39d7e9882f7',	NULL,	NULL,	NULL,	NULL,	NULL,	'1',	'2026-04-12 12:05:07.838053+00',	'2026-04-12 12:05:07.838053+00',	NULL,	NULL),
(4,	5,	2,	1,	NULL,	'TEST-INV-EB-X41-1',	'71bbe43a-2074-46cf-b94b-c1804a957385',	NULL,	NULL,	NULL,	NULL,	NULL,	'1',	'2026-04-12 12:05:07.838053+00',	'2026-04-12 12:05:07.838053+00',	NULL,	NULL);

DROP TABLE IF EXISTS "equipment_models";
DROP SEQUENCE IF EXISTS "public".equipment_models_id_seq;
CREATE SEQUENCE "public".equipment_models_id_seq INCREMENT 1 MINVALUE 1 MAXVALUE 9223372036854775807 START 10 CACHE 1;

CREATE TABLE "public"."equipment_models" (
    "id" bigint DEFAULT nextval('equipment_models_id_seq') NOT NULL,
    "category_id" bigint NOT NULL,
    "manufacturer" character varying(100),
    "model_name" character varying(200) NOT NULL,
    "model_number" character varying(100),
    "specifications" jsonb,
    "default_warranty_months" bigint DEFAULT '12',
    "image_url" character varying(255),
    "description" text,
    "is_active" boolean DEFAULT true NOT NULL,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    CONSTRAINT "equipment_models_pkey" PRIMARY KEY ("id")
)
WITH (oids = false);

CREATE INDEX idx_equipment_models_is_active ON public.equipment_models USING btree (is_active);

CREATE INDEX idx_equipment_models_category_id ON public.equipment_models USING btree (category_id);

TRUNCATE "equipment_models";
INSERT INTO "equipment_models" ("id", "category_id", "manufacturer", "model_name", "model_number", "specifications", "default_warranty_months", "image_url", "description", "is_active", "created_at", "updated_at") VALUES
(2,	2,	'TEST-Dell',	'TEST-Dell Latitude 5520',	NULL,	NULL,	12,	NULL,	NULL,	'1',	'2026-04-12 11:57:33.885218+00',	'2026-04-12 11:57:33.885218+00'),
(3,	2,	'TEST-HP',	'TEST-HP ProBook 450',	NULL,	NULL,	12,	NULL,	NULL,	'1',	'2026-04-12 11:57:33.885218+00',	'2026-04-12 11:57:33.885218+00'),
(4,	3,	'TEST-LG',	'TEST-LG UltraWide 34',	NULL,	NULL,	12,	NULL,	NULL,	'1',	'2026-04-12 11:57:33.885218+00',	'2026-04-12 11:57:33.885218+00'),
(5,	4,	'TEST-Epson',	'TEST-Epson EB-X41',	NULL,	NULL,	12,	NULL,	NULL,	'1',	'2026-04-12 11:57:33.885218+00',	'2026-04-12 11:57:33.885218+00'),
(6,	2,	'TEST-Dell',	'TEST-Dell Latitude 5520',	NULL,	NULL,	12,	NULL,	NULL,	'1',	'2026-04-12 12:05:07.83348+00',	'2026-04-12 12:05:07.83348+00'),
(7,	2,	'TEST-HP',	'TEST-HP ProBook 450',	NULL,	NULL,	12,	NULL,	NULL,	'1',	'2026-04-12 12:05:07.83348+00',	'2026-04-12 12:05:07.83348+00'),
(8,	3,	'TEST-LG',	'TEST-LG UltraWide 34',	NULL,	NULL,	12,	NULL,	NULL,	'1',	'2026-04-12 12:05:07.83348+00',	'2026-04-12 12:05:07.83348+00'),
(9,	4,	'TEST-Epson',	'TEST-Epson EB-X41',	NULL,	NULL,	12,	NULL,	NULL,	'1',	'2026-04-12 12:05:07.83348+00',	'2026-04-12 12:05:07.83348+00');

DROP TABLE IF EXISTS "equipment_status_histories";
DROP SEQUENCE IF EXISTS "public".equipment_status_histories_id_seq;
CREATE SEQUENCE "public".equipment_status_histories_id_seq INCREMENT 1 MINVALUE 1 MAXVALUE 9223372036854775807 CACHE 1;

CREATE TABLE "public"."equipment_status_histories" (
    "id" bigint DEFAULT nextval('equipment_status_histories_id_seq') NOT NULL,
    "instance_id" bigint NOT NULL,
    "from_status_id" bigint,
    "to_status_id" bigint NOT NULL,
    "changed_by" bigint,
    "reason" text,
    "changed_at" timestamptz NOT NULL,
    CONSTRAINT "equipment_status_histories_pkey" PRIMARY KEY ("id")
)
WITH (oids = false);

CREATE INDEX idx_equipment_status_histories_changed_by ON public.equipment_status_histories USING btree (changed_by);

CREATE INDEX idx_equipment_status_histories_instance_id ON public.equipment_status_histories USING btree (instance_id);

TRUNCATE "equipment_status_histories";

DROP TABLE IF EXISTS "equipment_statuses";
DROP SEQUENCE IF EXISTS "public".equipment_statuses_id_seq;
CREATE SEQUENCE "public".equipment_statuses_id_seq INCREMENT 1 MINVALUE 1 MAXVALUE 9223372036854775807 START 13 CACHE 1;

CREATE TABLE "public"."equipment_statuses" (
    "id" bigint DEFAULT nextval('equipment_statuses_id_seq') NOT NULL,
    "code" character varying(50) NOT NULL,
    "name" character varying(100) NOT NULL,
    "color" character varying(20),
    "description" text,
    "is_system" boolean DEFAULT false NOT NULL,
    CONSTRAINT "equipment_statuses_pkey" PRIMARY KEY ("id")
)
WITH (oids = false);

CREATE UNIQUE INDEX idx_equipment_statuses_code ON public.equipment_statuses USING btree (code);

TRUNCATE "equipment_statuses";
INSERT INTO "equipment_statuses" ("id", "code", "name", "color", "description", "is_system") VALUES
(1,	'available',	'Доступно',	'#22c55e',	NULL,	'1'),
(2,	'in_use',	'В использовании',	'#3b82f6',	NULL,	'1'),
(3,	'reserved',	'Забронировано',	'#f59e0b',	NULL,	'1'),
(4,	'maintenance',	'В ремонте',	'#ef4444',	NULL,	'1'),
(5,	'written_off',	'Списано',	'#6b7280',	NULL,	'1'),
(6,	'lost',	'Утеряно',	'#7f1d1d',	NULL,	'1');

DROP TABLE IF EXISTS "locations";
DROP SEQUENCE IF EXISTS "public".locations_id_seq;
CREATE SEQUENCE "public".locations_id_seq INCREMENT 1 MINVALUE 1 MAXVALUE 9223372036854775807 START 8 CACHE 1;

CREATE TABLE "public"."locations" (
    "id" bigint DEFAULT nextval('locations_id_seq') NOT NULL,
    "name" character varying(100) NOT NULL,
    "building" character varying(50),
    "room" character varying(20),
    "description" text,
    "is_active" boolean DEFAULT true NOT NULL,
    "created_at" timestamptz NOT NULL,
    CONSTRAINT "locations_pkey" PRIMARY KEY ("id")
)
WITH (oids = false);

CREATE UNIQUE INDEX idx_locations_name ON public.locations USING btree (name);

TRUNCATE "locations";
INSERT INTO "locations" ("id", "name", "building", "room", "description", "is_active", "created_at") VALUES
(2,	'TEST-Кабинет ИСиТ',	'Главный корпус',	'301',	NULL,	'1',	'2026-04-12 11:57:33.881412+00'),
(3,	'TEST-Лаборатория 1',	'Главный корпус',	'302',	NULL,	'1',	'2026-04-12 11:57:33.881412+00'),
(4,	'TEST-Склад',	'Главный корпус',	'101',	NULL,	'1',	'2026-04-12 11:57:33.881412+00');

DROP TABLE IF EXISTS "notifications";
DROP SEQUENCE IF EXISTS "public".notifications_id_seq;
CREATE SEQUENCE "public".notifications_id_seq INCREMENT 1 MINVALUE 1 MAXVALUE 9223372036854775807 CACHE 1;

CREATE TABLE "public"."notifications" (
    "id" bigint DEFAULT nextval('notifications_id_seq') NOT NULL,
    "user_id" bigint NOT NULL,
    "title" character varying(200) NOT NULL,
    "message" text NOT NULL,
    "type" character varying(50) DEFAULT 'info' NOT NULL,
    "is_read" boolean DEFAULT false NOT NULL,
    "related_type" character varying(50),
    "related_id" bigint,
    "created_at" timestamptz NOT NULL,
    "read_at" timestamptz,
    CONSTRAINT "notifications_pkey" PRIMARY KEY ("id"),
    CONSTRAINT "chk_notifications_type" CHECK (((type)::text = ANY ((ARRAY['info'::character varying, 'warning'::character varying, 'error'::character varying, 'success'::character varying])::text[])))
)
WITH (oids = false);

CREATE INDEX idx_notifications_is_read ON public.notifications USING btree (is_read);

CREATE INDEX idx_notifications_user_id ON public.notifications USING btree (user_id);

TRUNCATE "notifications";

DROP TABLE IF EXISTS "ticket_items";
DROP SEQUENCE IF EXISTS "public".ticket_items_id_seq;
CREATE SEQUENCE "public".ticket_items_id_seq INCREMENT 1 MINVALUE 1 MAXVALUE 9223372036854775807 START 3 CACHE 1;

CREATE TABLE "public"."ticket_items" (
    "id" bigint DEFAULT nextval('ticket_items_id_seq') NOT NULL,
    "ticket_id" bigint NOT NULL,
    "instance_id" bigint NOT NULL,
    "quantity" bigint DEFAULT '1' NOT NULL,
    "comment" text,
    "action_type" character varying(50) DEFAULT 'request' NOT NULL,
    "status" character varying(50) DEFAULT 'pending' NOT NULL,
    "processed_by" bigint,
    "processed_at" timestamptz,
    "rejection_reason" text,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    CONSTRAINT "ticket_items_pkey" PRIMARY KEY ("id"),
    CONSTRAINT "chk_ticket_items_action_type" CHECK (((action_type)::text = ANY ((ARRAY['request'::character varying, 'repair'::character varying, 'move'::character varying, 'write_off'::character varying, 'return'::character varying])::text[]))),
    CONSTRAINT "chk_ticket_items_status" CHECK (((status)::text = ANY ((ARRAY['pending'::character varying, 'approved'::character varying, 'rejected'::character varying, 'completed'::character varying, 'cancelled'::character varying])::text[])))
)
WITH (oids = false);

CREATE INDEX idx_ticket_items_processed_by ON public.ticket_items USING btree (processed_by);

CREATE INDEX idx_ticket_items_instance_id ON public.ticket_items USING btree (instance_id);

CREATE UNIQUE INDEX idx_ticket_instance_action ON public.ticket_items USING btree (ticket_id, instance_id);

CREATE INDEX idx_ticket_items_ticket_id ON public.ticket_items USING btree (ticket_id);

TRUNCATE "ticket_items";
INSERT INTO "ticket_items" ("id", "ticket_id", "instance_id", "quantity", "comment", "action_type", "status", "processed_by", "processed_at", "rejection_reason", "created_at", "updated_at") VALUES
(2,	1,	1,	2,	'Обновлённый комментарий тестового добавления',	'request',	'pending',	NULL,	NULL,	'',	'2026-04-12 12:37:02.485124+00',	'2026-04-12 12:37:09.947243+00');

DROP TABLE IF EXISTS "ticket_statuses";
DROP SEQUENCE IF EXISTS "public".ticket_statuses_id_seq;
CREATE SEQUENCE "public".ticket_statuses_id_seq INCREMENT 1 MINVALUE 1 MAXVALUE 9223372036854775807 START 7 CACHE 1;

CREATE TABLE "public"."ticket_statuses" (
    "id" bigint DEFAULT nextval('ticket_statuses_id_seq') NOT NULL,
    "code" character varying(50) NOT NULL,
    "name" character varying(100) NOT NULL,
    "color" character varying(20),
    "sort_order" bigint DEFAULT '0' NOT NULL,
    CONSTRAINT "ticket_statuses_pkey" PRIMARY KEY ("id")
)
WITH (oids = false);

CREATE UNIQUE INDEX idx_ticket_statuses_code ON public.ticket_statuses USING btree (code);

TRUNCATE "ticket_statuses";
INSERT INTO "ticket_statuses" ("id", "code", "name", "color", "sort_order") VALUES
(1,	'draft',	'Черновик',	'#9ca3af',	1),
(2,	'formed',	'Сформирована',	'#3b82f6',	2),
(3,	'in_progress',	'В процессе',	'#f59e0b',	3),
(4,	'completed',	'Завершена',	'#22c55e',	4),
(5,	'rejected',	'Отклонена',	'#ef4444',	5),
(6,	'cancelled',	'Отменена',	'#6b7280',	6);

DROP TABLE IF EXISTS "tickets";
DROP SEQUENCE IF EXISTS "public".tickets_id_seq;
CREATE SEQUENCE "public".tickets_id_seq INCREMENT 1 MINVALUE 1 MAXVALUE 9223372036854775807 START 2 CACHE 1;

CREATE TABLE "public"."tickets" (
    "id" bigint DEFAULT nextval('tickets_id_seq') NOT NULL,
    "ticket_number" character varying(20) NOT NULL,
    "title" character varying(200) NOT NULL,
    "description" text,
    "status_id" bigint NOT NULL,
    "priority" character varying(20) DEFAULT 'medium' NOT NULL,
    "author_id" bigint NOT NULL,
    "laborant_id" bigint,
    "approved_by" bigint,
    "due_date" timestamptz,
    "completed_at" timestamptz,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    CONSTRAINT "tickets_pkey" PRIMARY KEY ("id"),
    CONSTRAINT "chk_tickets_priority" CHECK (((priority)::text = ANY ((ARRAY['low'::character varying, 'medium'::character varying, 'high'::character varying, 'critical'::character varying])::text[])))
)
WITH (oids = false);

CREATE INDEX idx_tickets_approved_by ON public.tickets USING btree (approved_by);

CREATE INDEX idx_tickets_laborant_id ON public.tickets USING btree (laborant_id);

CREATE INDEX idx_tickets_author_id ON public.tickets USING btree (author_id);

CREATE INDEX idx_tickets_status_id ON public.tickets USING btree (status_id);

CREATE UNIQUE INDEX idx_tickets_ticket_number ON public.tickets USING btree (ticket_number);

TRUNCATE "tickets";
INSERT INTO "tickets" ("id", "ticket_number", "title", "description", "status_id", "priority", "author_id", "laborant_id", "approved_by", "due_date", "completed_at", "created_at", "updated_at") VALUES
(1,	'TKT-362300',	'Обновлённое название тестовой заявки',	'Новое описание тестовой заявки',	1,	'high',	1,	NULL,	NULL,	NULL,	NULL,	'2026-04-12 12:20:16.929362+00',	'2026-04-12 12:21:43.57304+00');

DROP TABLE IF EXISTS "users";
DROP SEQUENCE IF EXISTS "public".users_id_seq;
CREATE SEQUENCE "public".users_id_seq INCREMENT 1 MINVALUE 1 MAXVALUE 9223372036854775807 START 4 CACHE 1;

CREATE TABLE "public"."users" (
    "id" bigint DEFAULT nextval('users_id_seq') NOT NULL,
    "username" character varying(100) NOT NULL,
    "email" character varying(100) NOT NULL,
    "password_hash" character varying(255) NOT NULL,
    "role" character varying(20) NOT NULL,
    "full_name" character varying(200),
    "phone" character varying(20),
    "department" character varying(100) DEFAULT 'ИСиТ',
    "is_active" boolean DEFAULT true NOT NULL,
    "last_login_at" timestamptz,
    "created_at" timestamptz NOT NULL,
    "updated_at" timestamptz NOT NULL,
    CONSTRAINT "users_pkey" PRIMARY KEY ("id"),
    CONSTRAINT "chk_users_role" CHECK (((role)::text = ANY ((ARRAY['user'::character varying, 'laborant'::character varying, 'admin'::character varying])::text[])))
)
WITH (oids = false);

CREATE UNIQUE INDEX idx_users_email ON public.users USING btree (email);

CREATE UNIQUE INDEX idx_users_username ON public.users USING btree (username);

TRUNCATE "users";
INSERT INTO "users" ("id", "username", "email", "password_hash", "role", "full_name", "phone", "department", "is_active", "last_login_at", "created_at", "updated_at") VALUES
(1,	'test_profile',	'test_email@gmail.com',	'$2a$10$0xhaWomXupKA7rS0fzroxu8ZqTKZx65WXcHOP07.gqOZbsLs8K/lu',	'user',	'',	'',	'ИСиТ',	'1',	NULL,	'2026-04-12 11:14:39.659262+00',	'2026-04-12 11:14:39.659262+00'),
(3,	'TEST-prof1',	'test.prof1@isit.ru',	'$2a$10$X.vXKZz9ZqZ9ZqZ9ZqZ9Zu',	'user',	NULL,	NULL,	'ИСиТ',	'1',	NULL,	'2026-04-12 12:05:07.843686+00',	'2026-04-12 12:05:07.843686+00');

ALTER TABLE ONLY "public"."activity_logs" ADD CONSTRAINT "fk_activity_logs_user" FOREIGN KEY (user_id) REFERENCES users(id);
ALTER TABLE ONLY "public"."activity_logs" ADD CONSTRAINT "fk_tickets_activities" FOREIGN KEY (entity_id) REFERENCES tickets(id);

ALTER TABLE ONLY "public"."equipment_categories" ADD CONSTRAINT "fk_equipment_categories_parent" FOREIGN KEY (parent_id) REFERENCES equipment_categories(id);

ALTER TABLE ONLY "public"."equipment_instances" ADD CONSTRAINT "fk_equipment_models_instances" FOREIGN KEY (model_id) REFERENCES equipment_models(id);
ALTER TABLE ONLY "public"."equipment_instances" ADD CONSTRAINT "fk_equipment_statuses_instances" FOREIGN KEY (status_id) REFERENCES equipment_statuses(id);
ALTER TABLE ONLY "public"."equipment_instances" ADD CONSTRAINT "fk_locations_equipment" FOREIGN KEY (location_id) REFERENCES locations(id);
ALTER TABLE ONLY "public"."equipment_instances" ADD CONSTRAINT "fk_users_created_equipment" FOREIGN KEY (created_by) REFERENCES users(id);

ALTER TABLE ONLY "public"."equipment_models" ADD CONSTRAINT "fk_equipment_categories_models" FOREIGN KEY (category_id) REFERENCES equipment_categories(id);

ALTER TABLE ONLY "public"."equipment_status_histories" ADD CONSTRAINT "fk_equipment_instances_status_history" FOREIGN KEY (instance_id) REFERENCES equipment_instances(id);
ALTER TABLE ONLY "public"."equipment_status_histories" ADD CONSTRAINT "fk_equipment_status_histories_from_status" FOREIGN KEY (from_status_id) REFERENCES equipment_statuses(id);
ALTER TABLE ONLY "public"."equipment_status_histories" ADD CONSTRAINT "fk_equipment_status_histories_to_status" FOREIGN KEY (to_status_id) REFERENCES equipment_statuses(id);

ALTER TABLE ONLY "public"."notifications" ADD CONSTRAINT "fk_users_notifications" FOREIGN KEY (user_id) REFERENCES users(id);

ALTER TABLE ONLY "public"."ticket_items" ADD CONSTRAINT "fk_equipment_instances_ticket_items" FOREIGN KEY (instance_id) REFERENCES equipment_instances(id);
ALTER TABLE ONLY "public"."ticket_items" ADD CONSTRAINT "fk_tickets_items" FOREIGN KEY (ticket_id) REFERENCES tickets(id);

ALTER TABLE ONLY "public"."tickets" ADD CONSTRAINT "fk_ticket_statuses_tickets" FOREIGN KEY (status_id) REFERENCES ticket_statuses(id);
ALTER TABLE ONLY "public"."tickets" ADD CONSTRAINT "fk_users_authored_tickets" FOREIGN KEY (author_id) REFERENCES users(id);
ALTER TABLE ONLY "public"."tickets" ADD CONSTRAINT "fk_users_laborant_tickets" FOREIGN KEY (laborant_id) REFERENCES users(id);

-- 2026-04-12 16:32:46 UTC
