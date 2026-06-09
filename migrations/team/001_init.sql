-- Team Service Database Schema
-- Create teams table
CREATE TABLE IF NOT EXISTS teams (
    team_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    team_name VARCHAR(100) NOT NULL,
    created_by UUID NOT NULL, -- user_id from Auth Service
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_teams_created_by ON teams(created_by);

-- Create team_managers table (many-to-many)
CREATE TABLE IF NOT EXISTS team_managers (
    team_id UUID REFERENCES teams(team_id) ON DELETE CASCADE,
    user_id UUID NOT NULL,
    is_primary BOOLEAN DEFAULT FALSE, -- original creator
    added_at TIMESTAMP DEFAULT NOW(),
    PRIMARY KEY (team_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_team_managers_user ON team_managers(user_id);
CREATE INDEX IF NOT EXISTS idx_team_managers_primary ON team_managers(is_primary) WHERE is_primary = TRUE;

-- Create team_members table (many-to-many)
CREATE TABLE IF NOT EXISTS team_members (
    team_id UUID REFERENCES teams(team_id) ON DELETE CASCADE,
    user_id UUID NOT NULL,
    added_at TIMESTAMP DEFAULT NOW(),
    added_by UUID NOT NULL,
    PRIMARY KEY (team_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_team_members_user ON team_members(user_id);
CREATE INDEX IF NOT EXISTS idx_team_members_team ON team_members(team_id);

-- Function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Trigger for teams table
CREATE TRIGGER update_teams_updated_at BEFORE UPDATE ON teams
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
