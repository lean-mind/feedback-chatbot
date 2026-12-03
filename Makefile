# Shortcuts for Unix users. Every target runs the npm script of the same name, so the
# behaviour lives in one place (package.json) and Windows users get the same with npm.
.PHONY: setup dev check check-race export synthesize

setup dev check export synthesize:
	npm run $@

check-race:
	npm run check:race
