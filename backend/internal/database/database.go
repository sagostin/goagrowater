package database

import (
	"database/sql"
	"log"
	"time"

	"github.com/agrowater/backend/internal/config"
	_ "github.com/lib/pq"
)

func Connect(cfg *config.Config) (*sql.DB, error) {
	db, err := sql.Open("postgres", cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(10 * time.Minute)
	return db, nil
}

func Migrate(db *sql.DB) error {
	migrations := []string{
		`CREATE EXTENSION IF NOT EXISTS "uuid-ossp"`,
		`CREATE EXTENSION IF NOT EXISTS "postgis"`,

		`CREATE TABLE IF NOT EXISTS workspaces (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			name VARCHAR(255) NOT NULL,
			slug VARCHAR(255) UNIQUE NOT NULL,
			plan VARCHAR(50) DEFAULT 'free',
			settings JSONB DEFAULT '{}',
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		)`,

		`CREATE TABLE IF NOT EXISTS users (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			email VARCHAR(255) UNIQUE NOT NULL,
			password_hash VARCHAR(255),
			name VARCHAR(255),
			avatar_url TEXT,
			locale VARCHAR(10) DEFAULT 'en',
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		)`,

		`CREATE TABLE IF NOT EXISTS workspace_members (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			workspace_id UUID REFERENCES workspaces(id) ON DELETE CASCADE,
			user_id UUID REFERENCES users(id) ON DELETE CASCADE,
			role VARCHAR(50) NOT NULL DEFAULT 'engineer',
			invited_by UUID REFERENCES users(id),
			invited_at TIMESTAMPTZ DEFAULT NOW(),
			accepted_at TIMESTAMPTZ,
			UNIQUE(workspace_id, user_id)
		)`,

		`CREATE TABLE IF NOT EXISTS projects (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			workspace_id UUID REFERENCES workspaces(id) ON DELETE CASCADE,
			name VARCHAR(255) NOT NULL,
			description TEXT,
			location POINT,
			bounds GEOMETRY,
			climate_zone VARCHAR(100),
			settings JSONB DEFAULT '{}',
			created_by UUID REFERENCES users(id),
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		)`,

		`CREATE TABLE IF NOT EXISTS project_members (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			project_id UUID REFERENCES projects(id) ON DELETE CASCADE,
			user_id UUID REFERENCES users(id) ON DELETE CASCADE,
			role VARCHAR(50) NOT NULL DEFAULT 'editor',
			invited_by UUID REFERENCES users(id),
			invited_at TIMESTAMPTZ DEFAULT NOW(),
			accepted_at TIMESTAMPTZ,
			UNIQUE(project_id, user_id)
		)`,

		`CREATE TABLE IF NOT EXISTS project_share_links (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			project_id UUID REFERENCES projects(id) ON DELETE CASCADE,
			token VARCHAR(255) UNIQUE NOT NULL,
			password_hash VARCHAR(255),
			expires_at TIMESTAMPTZ,
			created_by UUID REFERENCES users(id),
			created_at TIMESTAMPTZ DEFAULT NOW()
		)`,

		`CREATE TABLE IF NOT EXISTS parcels (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			project_id UUID REFERENCES projects(id) ON DELETE CASCADE,
			name VARCHAR(255),
			geometry GEOMETRY(POLYGON, 4326),
			area_sqm FLOAT,
			perimeter_m FLOAT,
			elevation_m FLOAT,
			slope_degrees FLOAT,
			slope_aspect_degrees FLOAT,
			soil_type_id UUID,
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		)`,

		`CREATE TABLE IF NOT EXISTS crop_assignments (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			parcel_id UUID REFERENCES parcels(id) ON DELETE CASCADE,
			crop_id UUID,
			density_decimal FLOAT,
			row_spacing_m FLOAT,
			plant_spacing_m FLOAT,
			established_year INT,
			planned_replace_year INT
		)`,

		`CREATE TABLE IF NOT EXISTS crops (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			name VARCHAR(255) NOT NULL,
			name_zh VARCHAR(255),
			name_es VARCHAR(255),
			category VARCHAR(100),
			root_depth_cm FLOAT,
			effective_root_depth_cm FLOAT,
			kc_values JSONB DEFAULT '{}',
			peak_et_mm_day FLOAT,
			water_requirement_mm_season FLOAT,
			allowable_deficit FLOAT,
			row_spacing_min_m FLOAT,
			row_spacing_max_m FLOAT,
			plant_spacing_min_m FLOAT,
			plant_spacing_max_m FLOAT,
			tolerates_drought BOOLEAN DEFAULT FALSE,
			frost_tolerance_c FLOAT,
			tags TEXT[]
		)`,

		`CREATE TABLE IF NOT EXISTS soil_types (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			name VARCHAR(255) NOT NULL,
			name_zh VARCHAR(255),
			name_es VARCHAR(255),
			texture VARCHAR(100),
			bulk_density_g_cm3 FLOAT,
			field_capacity_vol_pct FLOAT,
			wilting_point_vol_pct FLOAT,
			available_water_mm_m FLOAT,
			infiltration_rate_mm_h FLOAT,
			compaction_risk VARCHAR(50),
			hydraulic_conductivity_m_day FLOAT
		)`,

		`CREATE TABLE IF NOT EXISTS irrigation_system_types (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			name VARCHAR(255) NOT NULL,
			description TEXT
		)`,

		`CREATE TABLE IF NOT EXISTS irrigation_systems (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			parcel_id UUID REFERENCES parcels(id) ON DELETE CASCADE,
			system_type_id UUID,
			design_parameters JSONB DEFAULT '{}',
			water_source_id UUID,
			design_flow_rate_l_h FLOAT,
			design_pressure_kpa FLOAT,
			created_at TIMESTAMPTZ DEFAULT NOW(),
			updated_at TIMESTAMPTZ DEFAULT NOW()
		)`,

		`CREATE TABLE IF NOT EXISTS irrigation_components (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			project_id UUID REFERENCES projects(id) ON DELETE CASCADE,
			category VARCHAR(100),
			name VARCHAR(255) NOT NULL,
			manufacturer VARCHAR(255),
			model VARCHAR(255),
			specs JSONB DEFAULT '{}',
			unit_cost_usd FLOAT,
			unit VARCHAR(100),
			references_json JSONB DEFAULT '[]'
		)`,

		`CREATE TABLE IF NOT EXISTS equipment_profiles (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			workspace_id UUID REFERENCES workspaces(id) ON DELETE CASCADE,
			name VARCHAR(255) NOT NULL,
			equipment_type VARCHAR(100),
			width_m FLOAT,
			length_m FLOAT,
			height_m FLOAT,
			min_turn_radius_m FLOAT,
			wheel_track_m FLOAT,
			ground_pressure_kpa FLOAT,
			attachment_width_m FLOAT,
			is_custom BOOLEAN DEFAULT FALSE
		)`,

		`CREATE TABLE IF NOT EXISTS project_equipment (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			project_id UUID REFERENCES projects(id) ON DELETE CASCADE,
			equipment_profile_id UUID,
			parcel_id UUID,
			notes TEXT
		)`,

		`CREATE TABLE IF NOT EXISTS field_paths (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			project_id UUID REFERENCES projects(id) ON DELETE CASCADE,
			parcel_id UUID,
			path_type VARCHAR(100),
			geometry GEOMETRY,
			width_m FLOAT,
			purpose TEXT,
			equipment_profile_id UUID,
			usage_count INT DEFAULT 0
		)`,

		`CREATE TABLE IF NOT EXISTS activity_logs (
			id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
			workspace_id UUID REFERENCES workspaces(id) ON DELETE CASCADE,
			project_id UUID,
			parcel_id UUID,
			user_id UUID REFERENCES users(id),
			action VARCHAR(100) NOT NULL,
			entity_type VARCHAR(100),
			entity_id UUID,
			details JSONB DEFAULT '{}',
			created_at TIMESTAMPTZ DEFAULT NOW()
		)`,

		`CREATE INDEX IF NOT EXISTS idx_activity_logs_workspace ON activity_logs(workspace_id)`,
		`CREATE INDEX IF NOT EXISTS idx_activity_logs_project ON activity_logs(project_id)`,
		`CREATE INDEX IF NOT EXISTS idx_activity_logs_created ON activity_logs(created_at DESC)`,

		`CREATE INDEX IF NOT EXISTS idx_projects_workspace ON projects(workspace_id)`,
		`CREATE INDEX IF NOT EXISTS idx_parcels_project ON parcels(project_id)`,
		`CREATE INDEX IF NOT EXISTS idx_parcels_geometry ON parcels USING GIST(geometry)`,
		`CREATE INDEX IF NOT EXISTS idx_field_paths_project ON field_paths(project_id)`,
		`CREATE INDEX IF NOT EXISTS idx_field_paths_parcel ON field_paths(parcel_id)`,
		`CREATE INDEX IF NOT EXISTS idx_workspace_members_user ON workspace_members(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_project_members_user ON project_members(user_id)`,
		`CREATE INDEX IF NOT EXISTS idx_crop_assignments_parcel ON crop_assignments(parcel_id)`,

		`CREATE OR REPLACE FUNCTION update_parcel_geometry()
		RETURNS TRIGGER AS $$
		BEGIN
			NEW.area_sqm := ST_Area(NEW.geometry, true);
			NEW.perimeter_m := ST_Perimeter(NEW.geometry);
			NEW.slope_degrees := degrees(ST_Slope(NEW.geometry, 0.001, 'WGS84'));
			NEW.slope_aspect_degrees := degrees(ST_Aspect(NEW.geometry, 0.001, 'WGS84'));
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql`,

		`DROP TRIGGER IF EXISTS trg_parcel_geometry ON parcels`,
		`CREATE TRIGGER trg_parcel_geometry
		BEFORE INSERT OR UPDATE OF geometry ON parcels
		FOR EACH ROW EXECUTE FUNCTION update_parcel_geometry()`,
	}

	for _, m := range migrations {
		if _, err := db.Exec(m); err != nil {
			log.Printf("migration failed: %s\nerror: %v", m[:50], err)
			return err
		}
	}

	log.Println("migrations complete")
	return nil
}
