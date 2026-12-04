export default {
  common: {
    cancel: 'Cancel',
    save: 'Save',
    delete: 'Delete',
    retry: 'Try again',
    emptyValue: '—'
  },
  auth: {
    requestFailed: 'Network request failed. Check your connection and try again.',
    loginSubtitle: 'Log in to manage your private networks',
    registerSubtitle: 'Create an account to start building private networks'
  },
  errors: {
    unexpected: 'Something went wrong. Please try again.',
    notLoggedIn: 'Your session has expired. Please log in again.',
    invalidRequest: 'Invalid request. Check the input and try again.',
    invalidUsername: 'Username must be 3–32 letters or digits.',
    invalidPassword: 'Password cannot be empty.',
    registerTooOften: 'Registration from this IP is too frequent. Please try again later.',
    usernameTaken: 'That username is already taken. Choose another.',
    incorrectCredentials: 'Incorrect username or password.',
    networkExists: 'A network with this name already exists.',
    networkNotExists: 'Network not found or access denied. Refresh and try again.',
    permissionDenied: 'You do not have permission to do that.',
    registrationDisabled: 'Registration is currently closed. Contact your administrator.',
    invalidNetworkName: 'Network name must be 3–32 letters or digits.',
    invalidDhcp: 'Enter a valid IPv4 CIDR address range, e.g. 192.168.202.0/24.',
    userNotExists: 'User not found. Refresh and try again.',
    cannotDeleteAdmin: 'Administrator accounts cannot be deleted.',
    invalidIp: 'Enter a valid IP address.',
    routeExcludeOutOfRange: 'Excluded addresses must be inside one of the device address ranges.',
    routeNotExists: 'Route not found. Refresh and try again.',
    deviceNotExists: 'Device not found or access denied. Refresh the device list.',
    cannotDeleteOnlineDevice: 'This device is online. Disconnect it before deleting.',
    invalidThreshold: 'The inactivity threshold must be greater than 0.',
    geoDBBusy: 'A database update is already in progress. Try again later.',
    geoDBFailed: 'The database operation failed. Please try again.',
    deviceIpConflict:
      'This IP is already assigned to another device in this network, including offline devices.',
    unknown: 'Something went wrong. Please try again (code {code}).'
  },
  login: {
    username: 'Username',
    password: 'Password',
    login: 'Log in',
    inputUsername: 'Enter your username',
    inputPassword: 'Enter your password',
    noAccount: "Don't have an account?"
  },
  register: {
    username: 'Username',
    password: 'Password',
    confirmPassword: 'Confirm password',
    register: 'Register',
    inputUsername: 'Enter 3–32 letters or digits',
    inputPassword: 'Enter a password',
    inputConfirmPassword: 'Enter the password again',
    passwordMismatch: 'Passwords do not match',
    usernameHelp: '3–32 letters or digits',
    haveAccount: 'Already have an account?'
  },
  loading: {
    title: 'Loading',
    failed: 'Could not load your account. Try again.'
  },
  user: {
    title: 'User',
    subtitle: 'Account details',
    username: 'Username',
    changePassword: 'Change password',
    oldPassword: 'Current password',
    newPassword: 'New password',
    update: 'Save new password',
    inputOldPassword: 'Enter your current password',
    inputNewPassword: 'Enter a new password',
    passwordHint: 'No format requirements. 12 or more characters are recommended.',
    changed: 'Password updated. Use the new password the next time you log in.',
    oldPasswordWrong: 'Current password is incorrect. Try again.',
    loadFailed: 'Could not load your account. Refresh the page and try again.'
  },
  network: {
    title: 'Network',
    subtitle: 'Create and manage private networks',
    add: 'New network',
    edit: 'Edit',
    delete: 'Delete',
    newTitle: 'New network',
    editTitle: 'Edit network',
    netName: 'Network name',
    netNameHelp: '3–32 letters or digits. Clients join the network by this name.',
    netNamePlaceholder: 'e.g. home-lab',
    password: 'Network password',
    passwordHelp: 'Used when clients join. After a change, connected clients must re-enter it.',
    passwordPlaceholder: 'Enter the network password',
    dhcp: 'Address range',
    dhcpHelp:
      'IPv4 range assigned to devices in this network. Must contain at least 2 usable addresses.',
    dhcpPlaceholder: 'e.g. 192.168.202.0/24',
    broadcast: 'Broadcast',
    broadcastPlaceholder: 'Choose on or off',
    broadcastHelp:
      'When on, broadcast packets are forwarded to other devices in the network. Usually kept on.',
    lease: 'Retention (days)',
    leaseHelp: 'Offline devices older than this are removed automatically. 0 keeps them forever.',
    leasePlaceholder: 'e.g. 30, or 0 to keep forever',
    action: 'Action',
    enable: 'On',
    disable: 'Off',
    confirmDelete:
      'Delete network “{name}”? All devices in this network will be removed too. This cannot be undone.',
    created: 'Network created.',
    updated: 'Network updated.',
    deleted: 'Network deleted.',
    loadFailed: 'Could not load networks. Try again.',
    empty: 'No networks yet. Create one so clients can join.'
  },
  device: {
    title: 'Device',
    subtitle: 'View and manage devices',
    edit: 'Change IP',
    editTitle: 'Change virtual IP address',
    save: 'Save',
    cancel: 'Cancel',
    addressRange: 'Usable address range (CIDR)',
    editHint:
      'Applies to clients that obtain an IP dynamically. Clients with a static IP keep their own configuration. Online devices disconnect and reconnect after saving; offline devices use the change on their next connection.',
    invalidIP:
      'Enter a valid IPv4 host address within this network, excluding the network and broadcast addresses.',
    updateSuccess: 'IP address updated.',
    delete: 'Delete',
    confirmDelete:
      'Delete device “{hostname}”? It will lose its assigned IP and must join the network again. This cannot be undone.',
    deleted: 'Device deleted.',
    loadFailed: 'Could not load devices. Try again.',
    empty: 'No devices yet. A device appears here after its first connection.',
    note: 'Traffic figures are cumulative and units adjust automatically. Times are server local time.',
    columns: {
      hostname: 'Hostname',
      network: 'Network',
      ip: 'IP address',
      country: 'Country',
      region: 'Region',
      rx: 'Total received',
      tx: 'Total sent',
      online: 'Status',
      os: 'OS',
      version: 'Version',
      lastActiveTime: 'Last active',
      action: 'Action'
    },
    status: {
      online: 'Online',
      offline: 'Offline'
    }
  },
  route: {
    title: 'Route',
    subtitle: 'Route traffic between private networks',
    add: 'Add route',
    delete: 'Delete',
    edit: 'Edit',
    addDevice: 'Add device range',
    deviceCidrRequired: 'Add at least one device address range.',
    addExclude: 'Add excluded range',
    excludeOutOfRange:
      'Excluded addresses must be a subnet of one of the device address ranges, e.g. 192.168.202.128/25.',
    invalidDeviceCidr: 'Enter a valid device address range, e.g. 192.168.202.0/24.',
    invalidDestinationCidr: 'Enter a valid destination address range, e.g. 10.0.0.0/8.',
    invalidNextHop: 'Enter a valid next hop IPv4 address.',
    modalTitle: 'New route',
    editModalTitle: 'Edit route',
    deviceHelp: 'Address ranges of the device that forwards traffic. You can add more than one.',
    excludesHelp:
      'Devices in these ranges ignore this route. Must be a subnet of one of the device address ranges.',
    destinationHelp: 'Remote address range reached through the next hop.',
    nextHopHelp: 'Virtual IP of the peer device that forwards traffic.',
    priorityHelp: 'Lower values are sent to clients first.',
    confirmDelete:
      'Delete this route? Traffic to the destination range will no longer be forwarded through this device.',
    created: 'Route added.',
    updated: 'Route updated.',
    deleted: 'Route deleted.',
    loadFailed: 'Could not load routes. Try again.',
    empty: 'No routes yet. Add one to let separate networks reach each other.',
    columns: {
      network: 'Network',
      device: 'Device range',
      excludes: 'Excluded addresses',
      destination: 'Destination range',
      nextHop: 'Next hop',
      priority: 'Priority',
      action: 'Action'
    },
    placeholder: {
      network: 'Select a network',
      device: 'e.g. 192.168.202.0/24',
      excludes: 'e.g. 192.168.202.128/25',
      destination: 'e.g. 10.0.0.0/8',
      nextHop: 'e.g. 192.168.202.2',
      priority: 'e.g. 10'
    }
  },
  statistics: {
    title: 'Statistics',
    subtitle: 'Usage overview',
    note: 'Traffic figures are cumulative for your account; units adjust automatically.',
    loadFailed: 'Could not load statistics. Try again.',
    columns: {
      net: 'Networks',
      device: 'Devices',
      rx: 'Total received',
      tx: 'Total sent'
    }
  },
  adminUser: {
    title: 'User',
    subtitle: 'User management',
    username: 'Username',
    password: 'Password',
    create: 'Create user',
    update: 'Reset password',
    delete: 'Delete',
    confirmDelete:
      'Delete user “{name}”? Their networks and devices will be deleted too. This cannot be undone.',
    passwordHelp: 'Resetting the password signs this user out everywhere.',
    usernamePlaceholder: 'e.g. alice',
    passwordPlaceholder: 'Enter a password',
    created: 'User created.',
    passwordUpdated: 'Password reset.',
    deleted: 'User deleted.',
    cannotDeleteAdmin: 'Administrator accounts cannot be deleted',
    loadFailed: 'Could not load users. Try again.',
    empty: 'No standard users yet.',
    columns: {
      username: 'Username',
      role: 'Role',
      network: 'Networks',
      device: 'Devices',
      rx: 'Total received',
      tx: 'Total sent',
      lastActiveTime: 'Last active',
      action: 'Action'
    },
    role: {
      admin: 'Administrator',
      normal: 'Standard user'
    }
  },
  adminSetting: {
    title: 'Settings',
    subtitle: 'Manage registration, user cleanup, and location databases',
    design: {
      workspace: 'CACAO / ADMINISTRATION',
      heading: 'System settings',
      description: 'Manage registration access, user cleanup, and location database updates.',
      preferences: 'General preferences',
      registerDescription: 'Control who can register and how often',
      cleanDescription: 'Remove inactive standard users automatically',
      autoSaved: 'Changes save automatically',
      cleanConfirm:
        'Remove standard users inactive for more than {days} days? Their networks and devices are deleted too. This cannot be undone.',
      cancel: 'Cancel',
      databaseHeading: 'Location databases',
      databaseDescription:
        'Checked hourly; a new file downloads once the interval has passed since the last successful update. Changes apply after you save.',
      hourly: 'Checked hourly',
      ipdbDescription: 'IPIP location database',
      mmdbDescription: 'MaxMind location database',
      enabled: 'Auto-update on',
      disabled: 'Auto-update off',
      updating: 'Updating',
      updateError: 'Action failed',
      rawFile:
        'Direct HTTP(S) links only. The URL must return a raw .ipdb / .mmdb file, not an archive; 256 MiB maximum.',
      unsaved: 'Unsaved changes',
      savedState: 'Settings saved',
      lookupOrder: 'Lookup order',
      lookupHelp:
        'New versions apply to future lookups. Existing device locations refresh as devices become active.',
      loadFailed: 'Unable to load database settings',
      basicLoadFailed: 'Unable to load general settings',
      saveFailed: 'Save failed. The previous value was restored.',
      retry: 'Reload'
    },
    geoDB: {
      url: 'Download URL',
      interval: 'Update interval',
      hours: 'hours',
      intervalHelp:
        'Once this many hours have passed since the last successful update, the hourly check downloads a new file. Set to 0 or clear the URL to disable.',
      invalidConfig:
        'Invalid settings. Use an HTTP(S) direct link and a whole number of hours (0 or more).',
      lastSuccess: 'Last successful update (local time)',
      never: 'Never updated',
      save: 'Save settings',
      update: 'Update now',
      savedHelp: 'Update now uses saved settings. Save your changes first.',
      invalidInterval: 'Enter a whole number of hours',
      saved: 'Settings saved',
      updated: 'Database updated'
    },
    register: {
      title: 'Registration',
      allowed: 'Allow registration',
      allowedHelp: 'When off, new users cannot register. Existing accounts are unaffected.',
      interval: 'Registration interval',
      intervalHelp: 'One registration per IP within this many minutes; 0 means no limit.',
      intervalUnit: 'min'
    },
    userClean: {
      title: 'User cleanup',
      auto: 'Auto-clean users',
      autoHelp: 'Inactive standard users are removed periodically.',
      threshold: 'Inactivity threshold',
      thresholdHelp:
        'Standard users inactive for more than this many days are removed, together with their networks and devices.',
      thresholdUnit: 'days',
      manual: 'Manual cleanup',
      clean: 'Clean up',
      success: 'Cleanup complete.'
    }
  },
  components: {
    sider: {
      statistics: 'Statistics',
      network: 'Network',
      device: 'Device',
      route: 'Route',
      user: 'User',
      setting: 'Settings',
      logout: 'Log out'
    },
    footer: {
      copyright: 'Cacao © {year}'
    },
    languageSwitch: {
      label: 'Switch language'
    }
  }
}
