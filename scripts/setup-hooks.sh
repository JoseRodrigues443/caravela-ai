#!/bin/sh

# Set the Git hooks directory to our shared .githooks directory
git config core.hooksPath .githooks

# Make all hooks executable
chmod +x .githooks/*

echo "Git hooks have been set up successfully! 🎉"
echo "The following hooks are now active:"
ls -l .githooks 