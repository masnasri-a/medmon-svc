#!/bin/bash

# Database Migration Script
# This script runs database migrations and optionally seeds data

set -e

# Load environment variables
if [ -f .env ]; then
    export $(cat .env | grep -v '^#' | xargs)
else
    echo "❌ .env file not found!"
    exit 1
fi

# Database connection parameters
DB_HOST=${DB_HOST:-localhost}
DB_PORT=${DB_PORT:-5432}
DB_USER=${DB_USER:-postgres}
DB_PASSWORD=${DB_PASSWORD:-postgres}
DB_NAME=${DB_NAME:-medmon}

# Set PGPASSWORD for psql
export PGPASSWORD=$DB_PASSWORD

echo "🗄️  Database Migration Tool"
echo "==========================="
echo ""
echo "Database: $DB_NAME"
echo "Host: $DB_HOST:$DB_PORT"
echo "User: $DB_USER"
echo ""

# Function to check if database exists
check_database() {
    psql -h $DB_HOST -p $DB_PORT -U $DB_USER -lqt | cut -d \| -f 1 | grep -qw $DB_NAME
}

# Function to create database if it doesn't exist
create_database() {
    echo "📦 Creating database '$DB_NAME'..."
    psql -h $DB_HOST -p $DB_PORT -U $DB_USER -c "CREATE DATABASE $DB_NAME;"
    echo "✅ Database created successfully!"
}

# Function to run migrations
run_migrations() {
    echo ""
    echo "🔄 Running migrations..."
    
    for migration in database/migrations/*.sql; do
        if [ -f "$migration" ]; then
            echo "  → Running $(basename $migration)..."
            psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f "$migration"
        fi
    done
    
    echo "✅ Migrations completed!"
}

# Function to seed data
seed_data() {
    echo ""
    echo "🌱 Seeding data..."
    
    for seed in database/seeds/*.sql; do
        if [ -f "$seed" ]; then
            echo "  → Running $(basename $seed)..."
            psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -f "$seed"
        fi
    done
    
    echo "✅ Data seeding completed!"
}

# Function to show usage
show_usage() {
    echo "Usage: $0 [OPTIONS]"
    echo ""
    echo "Options:"
    echo "  migrate       Run migrations only"
    echo "  seed          Run seeds only (requires migrations first)"
    echo "  fresh         Drop database, recreate, migrate, and seed"
    echo "  reset         Run migrations and seed"
    echo "  status        Check database connection"
    echo "  help          Show this help message"
    echo ""
}

# Main execution
case "${1:-reset}" in
    migrate)
        if ! check_database; then
            create_database
        fi
        run_migrations
        ;;
    
    seed)
        if ! check_database; then
            echo "❌ Database '$DB_NAME' does not exist. Run migration first."
            exit 1
        fi
        seed_data
        ;;
    
    fresh)
        echo "⚠️  WARNING: This will DROP the database '$DB_NAME' and recreate it!"
        read -p "Are you sure? (yes/no): " confirm
        if [ "$confirm" = "yes" ]; then
            echo "🗑️  Dropping database..."
            psql -h $DB_HOST -p $DB_PORT -U $DB_USER -c "DROP DATABASE IF EXISTS $DB_NAME;" 2>/dev/null || true
            create_database
            run_migrations
            seed_data
            echo ""
            echo "🎉 Fresh database setup complete!"
        else
            echo "❌ Operation cancelled."
            exit 1
        fi
        ;;
    
    reset)
        if ! check_database; then
            create_database
        fi
        run_migrations
        seed_data
        echo ""
        echo "🎉 Database setup complete!"
        ;;
    
    status)
        echo "🔍 Checking database connection..."
        if psql -h $DB_HOST -p $DB_PORT -U $DB_USER -c '\l' > /dev/null 2>&1; then
            echo "✅ Connected to PostgreSQL server"
            if check_database; then
                echo "✅ Database '$DB_NAME' exists"
                
                # Show table counts
                echo ""
                echo "📊 Database Statistics:"
                psql -h $DB_HOST -p $DB_PORT -U $DB_USER -d $DB_NAME -c "
                    SELECT 
                        'users' as table_name, COUNT(*) as records FROM users
                    UNION ALL
                    SELECT 'clients', COUNT(*) FROM clients
                    UNION ALL
                    SELECT 'alerts', COUNT(*) FROM alerts;
                "
            else
                echo "⚠️  Database '$DB_NAME' does not exist"
            fi
        else
            echo "❌ Cannot connect to PostgreSQL server"
            exit 1
        fi
        ;;
    
    help)
        show_usage
        ;;
    
    *)
        echo "❌ Unknown command: $1"
        echo ""
        show_usage
        exit 1
        ;;
esac

# Clear password
unset PGPASSWORD

echo ""
echo "📖 Database URL: postgresql://$DB_USER@$DB_HOST:$DB_PORT/$DB_NAME"
echo ""
