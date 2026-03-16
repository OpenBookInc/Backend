#!/bin/bash

# =============================================================================
# Grade Order Outcomes Script
# =============================================================================
# Determines outcomes (win/loss/void) for completed exchange orders based on
# market outcomes, and triggers payouts for winners and voided orders.
# Uses the shared .env file in the database/ directory.
#
# Usage: ./grade_order_outcomes.sh
# =============================================================================

source "$(dirname "${BASH_SOURCE[0]}")/common.sh"
run_go_script "grade-order-outcomes" "Grade Order Outcomes"
