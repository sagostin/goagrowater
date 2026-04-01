package database

import (
	"database/sql"
	"log"
)

var cropSeedData = []string{
	// Apples — based on FAO CropWat and ASABE S-523
	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111101', 'Apple (dwarf)', '苹果（矮化）', 'Manzana (enano)', 'tree_fruit', 90, 60, '{"initial":0.5,"development":0.8,"mid":1.1,"late":0.9}', 4.5, 850, 50, 3.0, 4.5, 1.0, 2.5, false, -25, '["high_density","orchard","north_america"]')
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111102', 'Apple (standard)', '苹果（标准）', 'Manzana (estándar)', 'tree_fruit', 120, 80, '{"initial":0.5,"development":0.8,"mid":1.1,"late":0.9}', 5.0, 950, 50, 4.5, 6.0, 2.0, 3.5, false, -25, '["orchard","north_america"]')
	ON CONFLICT (id) DO NOTHING`,

	// Cherries
	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111103', 'Sweet Cherry', '甜樱桃', 'Cereza Dulce', 'tree_fruit', 120, 80, '{"initial":0.45,"development":0.75,"mid":1.05,"late":0.85}', 4.8, 900, 50, 4.0, 5.5, 2.0, 3.5, false, -20, '["high_value","okanagan","north_america"]')
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111104', 'Sour Cherry', '酸樱桃', 'Cereza Acida', 'tree_fruit', 100, 70, '{"initial":0.45,"development":0.75,"mid":1.0,"late":0.85}', 4.5, 800, 50, 3.5, 5.0, 1.5, 3.0, false, -25, '["high_density","north_america"]')
	ON CONFLICT (id) DO NOTHING`,

	// Grapes
	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111105', 'Grape (wine)', '酿酒葡萄', 'Uva (vino)', 'vine', 150, 100, '{"initial":0.3,"development":0.6,"mid":0.85,"late":0.7}', 4.0, 650, 55, 2.0, 3.5, 1.0, 2.5, true, -20, '["wine","okanagan","drought_tolerant"]')
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111106', 'Grape (table)', '鲜食葡萄', 'Uva (mesa)', 'vine', 150, 100, '{"initial":0.35,"development":0.65,"mid":0.9,"late":0.75}', 4.5, 750, 50, 2.0, 3.5, 1.0, 2.5, false, -20, '["table","high_value"]')
	ON CONFLICT (id) DO NOTHING`,

	// Peaches
	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111107', 'Peach', '桃', 'Melocotón', 'tree_fruit', 100, 70, '{"initial":0.4,"development":0.75,"mid":1.0,"late":0.85}', 5.0, 850, 50, 4.0, 5.5, 1.5, 3.5, false, -20, '["stone_fruit","north_america"]')
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111108', 'Nectarine', '油桃', 'Nectarina', 'tree_fruit', 100, 70, '{"initial":0.4,"development":0.75,"mid":1.0,"late":0.85}', 5.0, 850, 50, 4.0, 5.5, 1.5, 3.5, false, -20, '["stone_fruit","north_america"]')
	ON CONFLICT (id) DO NOTHING`,

	// Pears
	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111109', 'Pear', '梨', 'Pera', 'tree_fruit', 120, 80, '{"initial":0.45,"development":0.75,"mid":1.05,"late":0.9}', 4.5, 850, 50, 4.5, 5.5, 2.0, 3.5, false, -25, '["tree_fruit","north_america"]')
	ON CONFLICT (id) DO NOTHING`,

	// Apricot
	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111110', 'Apricot', '杏', 'Albaricoque', 'tree_fruit', 100, 70, '{"initial":0.4,"development":0.75,"mid":0.95,"late":0.8}', 4.5, 750, 50, 4.0, 5.5, 1.5, 3.5, false, -20, '["stone_fruit","north_america"]')
	ON CONFLICT (id) DO NOTHING`,

	// Plums
	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111111', 'Plum', '李子', 'Ciruela', 'tree_fruit', 100, 70, '{"initial":0.4,"development":0.75,"mid":0.95,"late":0.8}', 4.5, 750, 50, 4.0, 5.5, 1.5, 3.5, false, -22, '["stone_fruit","north_america"]')
	ON CONFLICT (id) DO NOTHING`,

	// Berries
	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111112', 'Blueberry', '蓝莓', 'Arándano', 'berry', 50, 40, '{"initial":0.4,"development":0.7,"mid":1.0,"late":0.85}', 4.0, 700, 50, 2.5, 3.5, 0.5, 1.5, false, -20, '["berry","high_value","north_america"]')
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111113', 'Raspberry', '覆盆子', 'Frambuesa', 'berry', 40, 30, '{"initial":0.4,"development":0.7,"mid":0.95,"late":0.8}', 3.5, 600, 50, 2.0, 3.0, 0.3, 0.9, false, -20, '["berry","high_value"]')
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111114', 'Strawberry', '草莓', 'Fresa', 'berry', 30, 25, '{"initial":0.4,"development":0.7,"mid":0.85,"late":0.7}', 3.0, 500, 50, 1.5, 2.5, 0.2, 0.5, false, -10, '["berry","high_value","annual"]')
	ON CONFLICT (id) DO NOTHING`,

	// Hops (relevant for Okanagan craft beer)
	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111115', 'Hops', '啤酒花', 'Lúpulo', 'climb', 120, 80, '{"initial":0.3,"development":0.6,"mid":1.05,"late":0.85}', 4.5, 750, 55, 2.0, 3.0, 0.3, 0.8, false, -15, '["specialty","okanagan"]')
	ON CONFLICT (id) DO NOTHING`,

	// Lavender (Okanagan specialty)
	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111116', 'Lavender', '薰衣草', 'Lavanda', 'perennial', 60, 45, '{"initial":0.3,"development":0.5,"mid":0.7,"late":0.55}', 3.0, 400, 60, 1.2, 2.0, 0.3, 0.6, true, -15, '["perennial","okanagan","essential_oil","drought_tolerant"]')
	ON CONFLICT (id) DO NOTHING`,

	// Almonds
	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111117', 'Almond', '杏仁', 'Almendra', 'tree_fruit', 180, 120, '{"initial":0.4,"development":0.75,"mid":1.0,"late":0.85}', 5.5, 1100, 50, 5.0, 7.0, 3.0, 5.0, true, -20, '["nut","drought_tolerant","california"]')
	ON CONFLICT (id) DO NOTHING`,

	// Walnuts
	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111118', 'Walnut', '核桃', 'Nogal', 'tree_fruit', 200, 140, '{"initial":0.4,"development":0.75,"mid":1.0,"late":0.85}', 5.0, 1050, 50, 6.0, 8.0, 4.0, 6.0, false, -20, '["nut","north_america"]')
	ON CONFLICT (id) DO NOTHING`,

	// Pistachios
	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111119', 'Pistachio', '开心果', 'Pistacho', 'tree_fruit', 200, 150, '{"initial":0.3,"development":0.6,"mid":0.85,"late":0.7}', 4.5, 900, 55, 5.0, 7.0, 3.0, 5.0, true, -15, '["nut","drought_tolerant","california"]')
	ON CONFLICT (id) DO NOTHING`,

	// Olives (climate change crop for Okanagan)
	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111120', 'Olive', '橄榄', 'Olivo', 'tree_fruit', 180, 120, '{"initial":0.25,"development":0.55,"mid":0.7,"late":0.6}', 3.5, 600, 60, 5.0, 7.0, 3.0, 5.0, true, -10, '["mediterranean","drought_tolerant","oil"]')
	ON CONFLICT (id) DO NOTHING`,

	// Field crops for cover cropping
	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111121', 'Alfalfa', '苜蓿', 'Alfalfa', 'legume', 150, 100, '{"initial":0.4,"development":0.85,"mid":1.2,"late":1.1}', 6.0, 1200, 50, 0.15, 0.25, 0.0, 0.0, true, -10, '["cover_crop","nitrogen_fixation","perennial"]')
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111122', 'Wheat', '小麦', 'Trigo', 'grain', 100, 70, '{"initial":0.3,"development":0.7,"mid":1.1,"late":0.6}', 5.0, 550, 55, 0.15, 0.25, 0.0, 0.0, true, -5, '["grain","annual","cover_crop"]')
	ON CONFLICT (id) DO NOTHING`,

	// Additional vegetable crops
	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111123', 'Tomato', '番茄', 'Tomate', 'vegetable', 60, 45, '{"initial":0.4,"development":0.7,"mid":1.05,"late":0.8}', 5.5, 700, 50, 1.2, 1.8, 0.4, 0.6, false, 0, '["vegetable","high_value","processing"]')
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111124', 'Bell Pepper', '甜椒', 'Pimiento', 'vegetable', 50, 40, '{"initial":0.35,"development":0.7,"mid":1.0,"late":0.85}', 5.0, 650, 50, 0.45, 0.6, 0.25, 0.35, false, 0, '["vegetable","high_value","greenhouse"]')
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111125', 'Cucumber', '黄瓜', 'Pepino', 'vegetable', 40, 30, '{"initial":0.4,"development":0.7,"mid":0.9,"late":0.75}', 4.5, 600, 50, 0.6, 1.2, 0.3, 0.5, false, 0, '["vegetable","high_value","trellis"]')
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111126', 'Potato', '土豆', 'Papa', 'vegetable', 40, 30, '{"initial":0.3,"development":0.7,"mid":1.1,"late":0.7}', 5.5, 650, 50, 0.75, 0.9, 0.25, 0.35, false, -2, '["vegetable","root_crop","processing"]')
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111127', 'Carrot', '胡萝卜', 'Zanahoria', 'vegetable', 30, 25, '{"initial":0.3,"development":0.65,"mid":0.95,"late":0.8}', 4.0, 550, 50, 0.03, 0.08, 0.02, 0.05, false, -3, '["vegetable","root_crop","fresh_market"]')
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111128', 'Corn', '玉米', 'Maíz', 'grain', 100, 75, '{"initial":0.3,"development":0.7,"mid":1.2,"late":0.6}', 6.5, 800, 50, 0.6, 0.8, 0.2, 0.3, false, -2, '["grain","row_crop","silage"]')
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111129', 'Barley', '大麦', 'Cebada', 'grain', 80, 60, '{"initial":0.3,"development":0.7,"mid":1.1,"late":0.5}', 5.5, 500, 55, 0.12, 0.18, 0.0, 0.0, true, -5, '["grain","annual","feed"]')
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111130', 'Hazelnut', '榛子', 'Avellana', 'tree_fruit', 150, 100, '{"initial":0.3,"development":0.6,"mid":0.95,"late":0.8}', 4.5, 800, 55, 4.0, 6.0, 2.5, 4.0, true, -25, '["nut","perennial","okanagan"]')
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111131', 'Fig', '无花果', 'Higo', 'tree_fruit', 120, 80, '{"initial":0.25,"development":0.55,"mid":0.8,"late":0.65}', 3.5, 550, 60, 3.0, 5.0, 2.0, 3.5, true, -10, '["mediterranean","drought_tolerant","fresh_dry"]')
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111132', 'Pomegranate', '石榴', 'Granada', 'tree_fruit', 150, 100, '{"initial":0.25,"development":0.55,"mid":0.75,"late":0.6}', 3.0, 500, 60, 3.0, 5.0, 2.0, 3.5, true, -10, '["mediterranean","drought_tolerant","super_fruit"]')
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111133', 'Quince', '榅桲', 'Membrillo', 'tree_fruit', 120, 80, '{"initial":0.35,"development":0.7,"mid":0.95,"late":0.8}', 4.0, 700, 55, 4.0, 5.5, 2.0, 3.5, true, -20, '["tree_fruit","heritage","preserves"]')
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111134', 'Saskatoon Berry', '萨斯卡通浆果', 'Arándano Saskatoon', 'berry', 60, 45, '{"initial":0.4,"development":0.7,"mid":1.0,"late":0.85}', 4.0, 650, 50, 2.0, 3.0, 0.6, 1.2, true, -35, '["berry","native","north_america"]')
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO crops (id, name, name_zh, name_es, category, root_depth_cm, effective_root_depth_cm, kc_values, peak_et_mm_day, water_requirement_mm_season, allowable_deficit, row_spacing_min_m, row_spacing_max_m, plant_spacing_min_m, plant_spacing_max_m, tolerates_drought, frost_tolerance_c, tags)
	VALUES ('11111111-1111-1111-1111-111111111135', 'Black Currant', '黑醋栗', ' Grosella Negra', 'berry', 50, 40, '{"initial":0.35,"development":0.7,"mid":1.0,"late":0.8}', 4.5, 700, 50, 1.5, 2.5, 0.4, 0.8, true, -25, '["berry","high_value","processing"]')
	ON CONFLICT (id) DO NOTHING`,
}

var soilSeedData = []string{
	`INSERT INTO soil_types (id, name, name_zh, name_es, texture, bulk_density_g_cm3, field_capacity_vol_pct, wilting_point_vol_pct, available_water_mm_m, infiltration_rate_mm_h, compaction_risk, hydraulic_conductivity_m_day)
	VALUES ('22222222-2222-2222-2222-222222222201', 'Sandy Loam', '砂质壤土', 'Franco Arenoso', 'sandy_loam', 1.5, 28, 12, 16, 50, 'low', 1.5)
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO soil_types (id, name, name_zh, name_es, texture, bulk_density_g_cm3, field_capacity_vol_pct, wilting_point_vol_pct, available_water_mm_m, infiltration_rate_mm_h, compaction_risk, hydraulic_conductivity_m_day)
	VALUES ('22222222-2222-2222-2222-222222222202', 'Loam', '壤土', 'Franco', 'loam', 1.4, 35, 15, 20, 25, 'medium', 0.5)
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO soil_types (id, name, name_zh, name_es, texture, bulk_density_g_cm3, field_capacity_vol_pct, wilting_point_vol_pct, available_water_mm_m, infiltration_rate_mm_h, compaction_risk, hydraulic_conductivity_m_day)
	VALUES ('22222222-2222-2222-2222-222222222203', 'Silt Loam', '粉砂壤土', 'Franco Limoso', 'silt_loam', 1.35, 40, 18, 22, 15, 'medium', 0.25)
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO soil_types (id, name, name_zh, name_es, texture, bulk_density_g_cm3, field_capacity_vol_pct, wilting_point_vol_pct, available_water_mm_m, infiltration_rate_mm_h, compaction_risk, hydraulic_conductivity_m_day)
	VALUES ('22222222-2222-2222-2222-222222222204', 'Clay Loam', '粘壤土', 'Franco Arcilloso', 'clay_loam', 1.45, 40, 22, 18, 10, 'high', 0.1)
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO soil_types (id, name, name_zh, name_es, texture, bulk_density_g_cm3, field_capacity_vol_pct, wilting_point_vol_pct, available_water_mm_m, infiltration_rate_mm_h, compaction_risk, hydraulic_conductivity_m_day)
	VALUES ('22222222-2222-2222-2222-222222222205', 'Sandy Clay', '砂质粘土', 'Arcilla Arenosa', 'sandy_clay', 1.55, 35, 20, 15, 5, 'high', 0.05)
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO soil_types (id, name, name_zh, name_es, texture, bulk_density_g_cm3, field_capacity_vol_pct, wilting_point_vol_pct, available_water_mm_m, infiltration_rate_mm_h, compaction_risk, hydraulic_conductivity_m_day)
	VALUES ('22222222-2222-2222-2222-222222222206', 'Clay', '粘土', 'Arcilla', 'clay', 1.25, 48, 27, 21, 3, 'very_high', 0.02)
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO soil_types (id, name, name_zh, name_es, texture, bulk_density_g_cm3, field_capacity_vol_pct, wilting_point_vol_pct, available_water_mm_m, infiltration_rate_mm_h, compaction_risk, hydraulic_conductivity_m_day)
	VALUES ('22222222-2222-2222-2222-222222222207', 'Sand', '沙土', 'Arena', 'sand', 1.6, 15, 5, 10, 200, 'low', 5.0)
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO soil_types (id, name, name_zh, name_es, texture, bulk_density_g_cm3, field_capacity_vol_pct, wilting_point_vol_pct, available_water_mm_m, infiltration_rate_mm_h, compaction_risk, hydraulic_conductivity_m_day)
	VALUES ('22222222-2222-2222-2222-222222222208', 'Silty Clay', '粉砂粘土', 'Arcilla Limosa', 'silty_clay', 1.3, 45, 25, 20, 5, 'very_high', 0.02)
	ON CONFLICT (id) DO NOTHING`,

	// Okanagan-specific soils
	`INSERT INTO soil_types (id, name, name_zh, name_es, texture, bulk_density_g_cm3, field_capacity_vol_pct, wilting_point_vol_pct, available_water_mm_m, infiltration_rate_mm_h, compaction_risk, hydraulic_conductivity_m_day)
	VALUES ('22222222-2222-2222-2222-222222222209', 'Okanagan Sandy Loam (Vine)', '奥根那根砂质壤土（葡萄）', 'Franco Arenoso Okanagan (vid)', 'sandy_loam', 1.45, 25, 10, 15, 60, 'low', 2.0)
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO soil_types (id, name, name_zh, name_es, texture, bulk_density_g_cm3, field_capacity_vol_pct, wilting_point_vol_pct, available_water_mm_m, infiltration_rate_mm_h, compaction_risk, hydraulic_conductivity_m_day)
	VALUES ('22222222-2222-2222-2222-222222222210', 'Okanagan Loam (Orchard)', '奥根那根壤土（果园）', 'Franco Okanagan (huerto)', 'loam', 1.4, 33, 14, 19, 30, 'medium', 0.6)
	ON CONFLICT (id) DO NOTHING`,

	// Additional soil types
	`INSERT INTO soil_types (id, name, name_zh, name_es, texture, bulk_density_g_cm3, field_capacity_vol_pct, wilting_point_vol_pct, available_water_mm_m, infiltration_rate_mm_h, compaction_risk, hydraulic_conductivity_m_day)
	VALUES ('22222222-2222-2222-2222-222222222211', 'Sandy Clay Loam', '砂质粘壤土', 'Franco Arcillo Arenoso', 'sandy_clay_loam', 1.5, 30, 16, 14, 15, 'medium', 0.15)
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO soil_types (id, name, name_zh, name_es, texture, bulk_density_g_cm3, field_capacity_vol_pct, wilting_point_vol_pct, available_water_mm_m, infiltration_rate_mm_h, compaction_risk, hydraulic_conductivity_m_day)
	VALUES ('22222222-2222-2222-2222-222222222212', 'Silty Clay Loam', '粉砂粘壤土', 'Franco Arcillo Limoso', 'silty_clay_loam', 1.35, 42, 24, 18, 8, 'high', 0.08)
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO soil_types (id, name, name_zh, name_es, texture, bulk_density_g_cm3, field_capacity_vol_pct, wilting_point_vol_pct, available_water_mm_m, infiltration_rate_mm_h, compaction_risk, hydraulic_conductivity_m_day)
	VALUES ('22222222-2222-2222-2222-222222222213', 'Loamy Sand', '壤质砂土', 'Arena Franca', 'loamy_sand', 1.55, 18, 8, 10, 100, 'low', 2.5)
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO soil_types (id, name, name_zh, name_es, texture, bulk_density_g_cm3, field_capacity_vol_pct, wilting_point_vol_pct, available_water_mm_m, infiltration_rate_mm_h, compaction_risk, hydraulic_conductivity_m_day)
	VALUES ('22222222-2222-2222-2222-222222222214', 'Peat', '泥炭土', 'Turba', 'peat', 0.8, 70, 40, 30, 0.5, 'low', 0.01)
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO soil_types (id, name, name_zh, name_es, texture, bulk_density_g_cm3, field_capacity_vol_pct, wilting_point_vol_pct, available_water_mm_m, infiltration_rate_mm_h, compaction_risk, hydraulic_conductivity_m_day)
	VALUES ('22222222-2222-2222-2222-222222222215', 'Skeletal (Rocky)', '骨骼土（岩石）', 'Esquelético', 'skeletal', 1.7, 15, 8, 7, 500, 'low', 10.0)
	ON CONFLICT (id) DO NOTHING`,

	// Thompson Valley specific
	`INSERT INTO soil_types (id, name, name_zh, name_es, texture, bulk_density_g_cm3, field_capacity_vol_pct, wilting_point_vol_pct, available_water_mm_m, infiltration_rate_mm_h, compaction_risk, hydraulic_conductivity_m_day)
	VALUES ('22222222-2222-2222-2222-222222222216', 'Thompson Valley Clay', '汤普森谷粘土', 'Arcilla del Valle Thompson', 'clay', 1.3, 50, 28, 22, 2, 'very_high', 0.015)
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO soil_types (id, name, name_zh, name_es, texture, bulk_density_g_cm3, field_capacity_vol_pct, wilting_point_vol_pct, available_water_mm_m, infiltration_rate_mm_h, compaction_risk, hydraulic_conductivity_m_day)
	VALUES ('22222222-2222-2222-2222-222222222217', 'Similkameen Valley Sandy', '锡米尔卡明谷沙土', 'Arena del Valle Similkameen', 'sand', 1.65, 12, 4, 8, 250, 'low', 8.0)
	ON CONFLICT (id) DO NOTHING`,
}

var irrigationSystemTypeSeedData = []string{
	`INSERT INTO irrigation_system_types (id, name, description)
	VALUES ('33333333-3333-3333-3333-333333333301', 'drip', 'Drip/trickle irrigation — high efficiency, low pressure, ideal for high-value fruit and vegetables')
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO irrigation_system_types (id, name, description)
	VALUES ('33333333-3333-3333-3333-333333333302', 'micro_sprinkler', 'Micro-sprinkler — gentle application, good for orchards and vineyards with frost protection needs')
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO irrigation_system_types (id, name, description)
	VALUES ('33333333-3333-3333-3333-333333333303', 'impact_sprinkler', 'Impact sprinkler — traditional overhead irrigation, suitable for pastures and lower-value crops')
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO irrigation_system_types (id, name, description)
	VALUES ('33333333-3333-3333-3333-333333333304', 'center_pivot', 'Center pivot — mechanical sprinkler system for large acreage row crops')
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO irrigation_system_types (id, name, description)
	VALUES ('33333333-3333-3333-3333-333333333305', 'surface', 'Surface/flood irrigation — gravity-fed, requires precise land grading')
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO irrigation_system_types (id, name, description)
	VALUES ('33333333-3333-3333-3333-333333333306', 'subsurface_drip', 'Subsurface drip (SDI) — buried drip lines, minimizes evaporation, max water efficiency')
	ON CONFLICT (id) DO NOTHING`,
}

var equipmentSeedData = []string{
	// Public (null workspace_id) equipment profiles — common orchard tractors
	`INSERT INTO equipment_profiles (id, workspace_id, name, equipment_type, width_m, length_m, height_m, min_turn_radius_m, wheel_track_m, ground_pressure_kpa, attachment_width_m, is_custom)
	VALUES ('44444444-4444-4444-4444-444444444401', NULL, 'John Deere 5M 5105M', 'tractor', 2.1, 4.2, 2.7, 4.5, 1.65, 85, 4.5, false)
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO equipment_profiles (id, workspace_id, name, equipment_type, width_m, length_m, height_m, min_turn_radius_m, wheel_track_m, ground_pressure_kpa, attachment_width_m, is_custom)
	VALUES ('44444444-4444-4444-4444-444444444402', NULL, 'John Deere 6M 6155M', 'tractor', 2.4, 4.8, 2.9, 5.0, 1.85, 95, 5.5, false)
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO equipment_profiles (id, workspace_id, name, equipment_type, width_m, length_m, height_m, min_turn_radius_m, wheel_track_m, ground_pressure_kpa, attachment_width_m, is_custom)
	VALUES ('44444444-4444-4444-4444-444444444403', NULL, ' orchard tractor (narrow)', 'tractor', 1.2, 3.5, 2.3, 3.0, 0.95, 70, 3.0, false)
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO equipment_profiles (id, workspace_id, name, equipment_type, width_m, length_m, height_m, min_turn_radius_m, wheel_track_m, ground_pressure_kpa, attachment_width_m, is_custom)
	VALUES ('44444444-4444-4444-4444-444444444404', NULL, 'Orchard Sprayer (self-propelled)', 'sprayer', 2.5, 5.5, 2.8, 5.5, 1.9, 120, 6.0, false)
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO equipment_profiles (id, workspace_id, name, equipment_type, width_m, length_m, height_m, min_turn_radius_m, wheel_track_m, ground_pressure_kpa, attachment_width_m, is_custom)
	VALUES ('44444444-4444-4444-4444-444444444405', NULL, 'Hydraulic Platform Harvester', 'harvester', 1.8, 6.0, 3.5, 6.0, 1.4, 100, 0.0, false)
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO equipment_profiles (id, workspace_id, name, equipment_type, width_m, length_m, height_m, min_turn_radius_m, wheel_track_m, ground_pressure_kpa, attachment_width_m, is_custom)
	VALUES ('44444444-4444-4444-4444-444444444406', NULL, 'Frost Wind Machine (tower)', 'wind_machine', 1.5, 1.5, 10.0, 0.0, 0.0, 35, 0.0, false)
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO equipment_profiles (id, workspace_id, name, equipment_type, width_m, length_m, height_m, min_turn_radius_m, wheel_track_m, ground_pressure_kpa, attachment_width_m, is_custom)
	VALUES ('44444444-4444-4444-4444-444444444407', NULL, 'Compact Utility Tractor', 'tractor', 1.5, 3.2, 2.2, 3.2, 1.2, 60, 2.5, false)
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO equipment_profiles (id, workspace_id, name, equipment_type, width_m, length_m, height_m, min_turn_radius_m, wheel_track_m, ground_pressure_kpa, attachment_width_m, is_custom)
	VALUES ('44444444-4444-4444-4444-444444444408', NULL, 'Vineyard Sprayer', 'sprayer', 1.4, 4.0, 2.4, 4.0, 1.1, 80, 3.0, false)
	ON CONFLICT (id) DO NOTHING`,

	// Additional equipment profiles
	`INSERT INTO equipment_profiles (id, workspace_id, name, equipment_type, width_m, length_m, height_m, min_turn_radius_m, wheel_track_m, ground_pressure_kpa, attachment_width_m, is_custom)
	VALUES ('44444444-4444-4444-4444-444444444409', NULL, 'Mechanical Berry Harvester', 'harvester', 1.6, 5.5, 3.0, 5.0, 1.3, 90, 0.0, false)
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO equipment_profiles (id, workspace_id, name, equipment_type, width_m, length_m, height_m, min_turn_radius_m, wheel_track_m, ground_pressure_kpa, attachment_width_m, is_custom)
	VALUES ('44444444-4444-4444-4444-444444444410', NULL, 'Fruit Bin Carrier', 'transport', 2.2, 4.0, 1.8, 5.5, 1.6, 150, 0.0, false)
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO equipment_profiles (id, workspace_id, name, equipment_type, width_m, length_m, height_m, min_turn_radius_m, wheel_track_m, ground_pressure_kpa, attachment_width_m, is_custom)
	VALUES ('44444444-4444-4444-4444-444444444411', NULL, 'Mechanical Pruning Tower', 'pruner', 2.0, 4.5, 4.5, 5.0, 1.5, 120, 0.0, false)
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO equipment_profiles (id, workspace_id, name, equipment_type, width_m, length_m, height_m, min_turn_radius_m, wheel_track_m, ground_pressure_kpa, attachment_width_m, is_custom)
	VALUES ('44444444-4444-4444-4444-444444444412', NULL, 'Canopy Sprayer (Airblast)', 'sprayer', 2.2, 5.0, 3.2, 5.5, 1.7, 110, 5.0, false)
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO equipment_profiles (id, workspace_id, name, equipment_type, width_m, length_m, height_m, min_turn_radius_m, wheel_track_m, ground_pressure_kpa, attachment_width_m, is_custom)
	VALUES ('44444444-4444-4444-4444-444444444413', NULL, 'Irrigation Pipe Trailer', 'transport', 2.0, 5.0, 2.0, 4.5, 1.4, 80, 0.0, false)
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO equipment_profiles (id, workspace_id, name, equipment_type, width_m, length_m, height_m, min_turn_radius_m, wheel_track_m, ground_pressure_kpa, attachment_width_m, is_custom)
	VALUES ('44444444-4444-4444-4444-444444444414', NULL, 'Mulcher/Chipper', 'maintenance', 2.0, 4.5, 3.0, 5.0, 1.5, 100, 0.0, false)
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO equipment_profiles (id, workspace_id, name, equipment_type, width_m, length_m, height_m, min_turn_radius_m, wheel_track_m, ground_pressure_kpa, attachment_width_m, is_custom)
	VALUES ('44444444-4444-4444-4444-444444444415', NULL, 'Row Crop Tractor (120HP)', 'tractor', 2.6, 5.0, 3.0, 5.5, 2.0, 100, 6.0, false)
	ON CONFLICT (id) DO NOTHING`,

	`INSERT INTO equipment_profiles (id, workspace_id, name, equipment_type, width_m, length_m, height_m, min_turn_radius_m, wheel_track_m, ground_pressure_kpa, attachment_width_m, is_custom)
	VALUES ('44444444-4444-4444-4444-444444444416', NULL, 'ATV/UTV (small transport)', 'transport', 1.2, 2.5, 1.4, 3.5, 1.0, 45, 0.0, false)
	ON CONFLICT (id) DO NOTHING`,
}

func SeedData(db *sql.DB) error {
	allSeedData := append(append(append(cropSeedData, soilSeedData...), irrigationSystemTypeSeedData...), equipmentSeedData...)
	for _, seed := range allSeedData {
		if _, err := db.Exec(seed); err != nil {
			log.Printf("seed error: %v\nquery: %s", err, seed[:50])
		}
	}
	log.Println("seed data complete")
	return nil
}
