#!/bin/bash

rm error.log 2>/dev/null

# Build the application
echo "Building application..."
BUILD_OUTPUT=$(go build -o calc 2>&1)
BUILD_EXIT_CODE=$?

if [ $BUILD_EXIT_CODE -ne 0 ]; then
    echo "Build failed. Writing errors to error.log"
    echo "=== Build Error ===" >error.log
    echo "$BUILD_OUTPUT" >>error.log
    exit 1
fi

echo "Build successful. Running tests..."

# Run all tests
TEST_OUTPUT=$(go test ./... 2>&1)
TEST_EXIT_CODE=$?

if [ $TEST_EXIT_CODE -ne 0 ]; then
    echo "Tests failed. Writing errors to error.log"
    echo "=== Test Error ===" >error.log
    echo "$TEST_OUTPUT" >>error.log
    exit 1
fi

echo "All tests passed successfully!"
exit 0
