-- Asset Service Database Schema
-- Create folders table
CREATE TABLE IF NOT EXISTS folders (
    folder_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    folder_name VARCHAR(100) NOT NULL,
    owner_id UUID NOT NULL, -- user_id from Auth Service
    parent_folder_id UUID REFERENCES folders(folder_id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_folders_owner ON folders(owner_id);
CREATE INDEX IF NOT EXISTS idx_folders_parent ON folders(parent_folder_id);

-- Create notes table
CREATE TABLE IF NOT EXISTS notes (
    note_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    note_name VARCHAR(100) NOT NULL,
    content TEXT,
    folder_id UUID REFERENCES folders(folder_id) ON DELETE CASCADE,
    owner_id UUID NOT NULL, -- user_id from Auth Service
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_notes_folder ON notes(folder_id);
CREATE INDEX IF NOT EXISTS idx_notes_owner ON notes(owner_id);

-- Create permissions table for sharing
CREATE TABLE IF NOT EXISTS permissions (
    permission_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    resource_type VARCHAR(20) NOT NULL CHECK (resource_type IN ('folder', 'note')),
    resource_id UUID NOT NULL,
    granted_to_user_id UUID NOT NULL,
    granted_by_user_id UUID NOT NULL,
    permission_level VARCHAR(20) NOT NULL CHECK (permission_level IN ('read', 'write')),
    created_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_permissions_resource ON permissions(resource_type, resource_id);
CREATE INDEX IF NOT EXISTS idx_permissions_user ON permissions(granted_to_user_id);
CREATE INDEX IF NOT EXISTS idx_permissions_granted_by ON permissions(granted_by_user_id);

-- Composite index for fast permission checks
CREATE INDEX IF NOT EXISTS idx_permissions_lookup 
    ON permissions(resource_type, resource_id, granted_to_user_id);

-- Create team_member_assets_cache for manager oversight
-- This will be populated by a background job that syncs team membership with assets
CREATE TABLE IF NOT EXISTS team_member_assets_cache (
    team_id UUID NOT NULL,
    manager_id UUID NOT NULL,
    member_id UUID NOT NULL,
    resource_type VARCHAR(20) NOT NULL CHECK (resource_type IN ('folder', 'note')),
    resource_id UUID NOT NULL,
    resource_name VARCHAR(100),
    updated_at TIMESTAMP DEFAULT NOW(),
    PRIMARY KEY (team_id, resource_id)
);

CREATE INDEX IF NOT EXISTS idx_team_assets_manager ON team_member_assets_cache(manager_id);
CREATE INDEX IF NOT EXISTS idx_team_assets_member ON team_member_assets_cache(member_id);

-- Function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Triggers for updated_at
CREATE TRIGGER update_folders_updated_at BEFORE UPDATE ON folders
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_notes_updated_at BEFORE UPDATE ON notes
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
