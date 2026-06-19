#!/bin/sh

# ANSI escape codes for coloring
RED='\033[0;31m'
GREEN='\033[0;32m'
NC='\033[0m'

echo "==================================="
echo "🚀 Running pre-commit hooks..."
echo "==================================="

echo "🧹 1. Running linter (make lint)..."
if ! make lint; then
    echo "${RED}❌ Linting failed. Commit aborted.${NC}"
    exit 1
fi
echo "${GREEN}✅ Lint passed.${NC}"

echo "🧪 2. Running tests (make test)..."
if ! make test; then
    echo "${RED}❌ Tests failed. Commit aborted.${NC}"
    exit 1
fi
echo "${GREEN}✅ Tests passed.${NC}"

echo "📚 3. Generating Swagger docs (make swagger)..."
if ! make swagger; then
    echo "${RED}❌ Swagger generation failed. Commit aborted.${NC}"
    exit 1
fi
echo "${GREEN}✅ Swagger passed.${NC}"

# Automatically stage any changes to the swagger docs directory
git add docs/

echo "==================================="
echo "${GREEN}🎉 All checks passed! Proceeding with commit.${NC}"
exit 0
