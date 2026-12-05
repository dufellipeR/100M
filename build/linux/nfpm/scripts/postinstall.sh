#!/bin/sh

# Update desktop database for .desktop file changes
# This makes the application appear in application menus and registers its capabilities.
if command -v update-desktop-database >/dev/null 2>&1; then
  echo "Updating desktop database..."
  update-desktop-database -q /usr/share/applications
else
  echo "Warning: update-desktop-database command not found. Desktop file may not be immediately recognized." >&2
fi

# Update MIME database for custom URL schemes (x-scheme-handler)
# This ensures the system knows how to handle your custom protocols.
if command -v update-mime-database >/dev/null 2>&1; then
  echo "Updating MIME database..."
  update-mime-database -n /usr/share/mime
else
  echo "Warning: update-mime-database command not found. Custom URL schemes may not be immediately recognized." >&2
fi

# Refresh the icon cache so the launcher shows the 21M icon right away
if command -v gtk-update-icon-cache >/dev/null 2>&1; then
  gtk-update-icon-cache -q -t -f /usr/share/icons/hicolor || true
fi

# Load the AppArmor profile that lets WebKitGTK sandbox web content
# (Ubuntu 24.04+ restricts unprivileged user namespaces).
if [ -f /etc/apparmor.d/twentyonem ] && command -v apparmor_parser >/dev/null 2>&1; then
  apparmor_parser -r -W /etc/apparmor.d/twentyonem || echo "Warning: could not load AppArmor profile for 21M." >&2
fi

exit 0
