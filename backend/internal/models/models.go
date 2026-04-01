package models

import (
	"encoding/json"
	"time"
)

type Workspace struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Slug      string          `json:"slug"`
	Plan      string          `json:"plan"`
	Settings  json.RawMessage `json:"settings"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Name         string    `json:"name"`
	AvatarURL    string    `json:"avatar_url"`
	Locale       string    `json:"locale"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type WorkspaceMember struct {
	ID          string     `json:"id"`
	WorkspaceID string     `json:"workspace_id"`
	UserID      string     `json:"user_id"`
	Role        string     `json:"role"`
	InvitedBy   *string    `json:"invited_by,omitempty"`
	InvitedAt   time.Time  `json:"invited_at"`
	AcceptedAt  *time.Time `json:"accepted_at,omitempty"`
	User        *User      `json:"user,omitempty"`
}

type Project struct {
	ID          string          `json:"id"`
	WorkspaceID string          `json:"workspace_id"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Location    *string         `json:"location"`
	Bounds      json.RawMessage `json:"bounds"`
	ClimateZone string          `json:"climate_zone"`
	Settings    json.RawMessage `json:"settings"`
	CreatedBy   string          `json:"created_by"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type ProjectMember struct {
	ID         string     `json:"id"`
	ProjectID  string     `json:"project_id"`
	UserID     string     `json:"user_id"`
	Role       string     `json:"role"`
	InvitedBy  *string    `json:"invited_by,omitempty"`
	InvitedAt  time.Time  `json:"invited_at"`
	AcceptedAt *time.Time `json:"accepted_at,omitempty"`
	User       *User      `json:"user,omitempty"`
}

type ProjectShareLink struct {
	ID           string     `json:"id"`
	ProjectID    string     `json:"project_id"`
	Token        string     `json:"token"`
	PasswordHash string     `json:"-"`
	ExpiresAt    *time.Time `json:"expires_at"`
	CreatedBy    string     `json:"created_by"`
	CreatedAt    time.Time  `json:"created_at"`
}

type Parcel struct {
	ID                 string          `json:"id"`
	ProjectID          string          `json:"project_id"`
	Name               string          `json:"name"`
	Geometry           json.RawMessage `json:"geometry"`
	AreaSqM            float64         `json:"area_sqm"`
	PerimeterM         float64         `json:"perimeter_m"`
	ElevationM         float64         `json:"elevation_m"`
	SlopeDegrees       float64         `json:"slope_degrees"`
	SlopeAspectDegrees float64         `json:"slope_aspect_degrees"`
	SoilTypeID         *string         `json:"soil_type_id"`
	CreatedAt          time.Time       `json:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at"`
}

type CropAssignment struct {
	ID                 string  `json:"id"`
	ParcelID           string  `json:"parcel_id"`
	CropID             string  `json:"crop_id"`
	DensityDecimal     float64 `json:"density_decimal"`
	RowSpacingM        float64 `json:"row_spacing_m"`
	PlantSpacingM      float64 `json:"plant_spacing_m"`
	EstablishedYear    int     `json:"established_year"`
	PlannedReplaceYear int     `json:"planned_replace_year"`
}

type Crop struct {
	ID                       string          `json:"id"`
	Name                     string          `json:"name"`
	NameZh                   string          `json:"name_zh"`
	NameEs                   string          `json:"name_es"`
	Category                 string          `json:"category"`
	RootDepthCm              float64         `json:"root_depth_cm"`
	EffectiveRootDepthCm     float64         `json:"effective_root_depth_cm"`
	KcValues                 json.RawMessage `json:"kc_values"`
	PeakETMmDay              float64         `json:"peak_et_mm_day"`
	WaterRequirementMmSeason float64         `json:"water_requirement_mm_season"`
	AllowableDeficit         float64         `json:"allowable_deficit"`
	RowSpacingMinM           float64         `json:"row_spacing_min_m"`
	RowSpacingMaxM           float64         `json:"row_spacing_max_m"`
	PlantSpacingMinM         float64         `json:"plant_spacing_min_m"`
	PlantSpacingMaxM         float64         `json:"plant_spacing_max_m"`
	ToleratesDrought         bool            `json:"tolerates_drought"`
	FrostToleranceC          float64         `json:"frost_tolerance_c"`
	Tags                     []string        `json:"tags"`
}

type SoilType struct {
	ID                    string  `json:"id"`
	Name                  string  `json:"name"`
	NameZh                string  `json:"name_zh"`
	NameEs                string  `json:"name_es"`
	Texture               string  `json:"texture"`
	BulkDensityGCm3       float64 `json:"bulk_density_g_cm3"`
	FieldCapacityVolPct   float64 `json:"field_capacity_vol_pct"`
	WiltingPointVolPct    float64 `json:"wilting_point_vol_pct"`
	AvailableWaterMmM     float64 `json:"available_water_mm_m"`
	InfiltrationRateMmH   float64 `json:"infiltration_rate_mm_h"`
	CompactionRisk        string  `json:"compaction_risk"`
	HydraulicConductivity float64 `json:"hydraulic_conductivity_m_day"`
}

type IrrigationSystemType struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type IrrigationSystem struct {
	ID                string          `json:"id"`
	ParcelID          string          `json:"parcel_id"`
	SystemTypeID      string          `json:"system_type_id"`
	DesignParameters  json.RawMessage `json:"design_parameters"`
	WaterSourceID     *string         `json:"water_source_id"`
	DesignFlowRateLH  float64         `json:"design_flow_rate_l_h"`
	DesignPressureKpa float64         `json:"design_pressure_kpa"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
}

type IrrigationComponent struct {
	ID             string          `json:"id"`
	ProjectID      string          `json:"project_id"`
	Category       string          `json:"category"`
	Name           string          `json:"name"`
	Manufacturer   string          `json:"manufacturer"`
	Model          string          `json:"model"`
	Specs          json.RawMessage `json:"specs"`
	UnitCostUSD    float64         `json:"unit_cost_usd"`
	Unit           string          `json:"unit"`
	ReferencesJSON json.RawMessage `json:"references"`
}

type EquipmentProfile struct {
	ID                string  `json:"id"`
	WorkspaceID       string  `json:"workspace_id"`
	Name              string  `json:"name"`
	EquipmentType     string  `json:"equipment_type"`
	WidthM            float64 `json:"width_m"`
	LengthM           float64 `json:"length_m"`
	HeightM           float64 `json:"height_m"`
	MinTurnRadiusM    float64 `json:"min_turn_radius_m"`
	WheelTrackM       float64 `json:"wheel_track_m"`
	GroundPressureKpa float64 `json:"ground_pressure_kpa"`
	AttachmentWidthM  float64 `json:"attachment_width_m"`
	IsCustom          bool    `json:"is_custom"`
}

type ProjectEquipment struct {
	ID                 string `json:"id"`
	ProjectID          string `json:"project_id"`
	EquipmentProfileID string `json:"equipment_profile_id"`
	ParcelID           string `json:"parcel_id,omitempty"`
	Notes              string `json:"notes"`
}

type FieldPath struct {
	ID                 string          `json:"id"`
	ProjectID          string          `json:"project_id"`
	ParcelID           string          `json:"parcel_id,omitempty"`
	PathType           string          `json:"path_type"`
	Geometry           json.RawMessage `json:"geometry"`
	WidthM             float64         `json:"width_m"`
	Purpose            string          `json:"purpose"`
	EquipmentProfileID string          `json:"equipment_profile_id,omitempty"`
	UsageCount         int             `json:"usage_count"`
}

type ActivityLog struct {
	ID          string          `json:"id"`
	WorkspaceID string          `json:"workspace_id"`
	ProjectID   *string         `json:"project_id,omitempty"`
	ParcelID    *string         `json:"parcel_id,omitempty"`
	UserID      string          `json:"user_id"`
	Action      string          `json:"action"`
	EntityType  string          `json:"entity_type"`
	EntityID    *string         `json:"entity_id,omitempty"`
	Details     json.RawMessage `json:"details,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
}

type ActivityLogEntry struct {
	ID         string    `json:"id"`
	Action     string    `json:"action"`
	EntityType string    `json:"entity_type"`
	EntityID   *string   `json:"entity_id,omitempty"`
	Details    string    `json:"details,omitempty"`
	UserName   string    `json:"user_name"`
	UserAvatar *string   `json:"user_avatar,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}
