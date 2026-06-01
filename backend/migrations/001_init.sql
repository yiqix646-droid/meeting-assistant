-- Meeting Assistant Database Schema
-- Run against SQL Server to create the database

IF NOT EXISTS (SELECT name FROM sys.databases WHERE name = N'meeting_assistant')
BEGIN
    CREATE DATABASE meeting_assistant;
END
GO

USE meeting_assistant;
GO

-- Tables are auto-created by GORM AutoMigrate.
-- This script is provided for manual setup reference.

-- meetings
-- media_files
-- transcripts
-- minutes
-- action_items
-- processing_jobs

-- Example connection string:
-- sqlserver://sa:YourPassword@localhost:1433?database=meeting_assistant&encrypt=disable
