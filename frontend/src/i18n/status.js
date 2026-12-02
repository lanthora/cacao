// Maps backend status codes (api/status.go) to user-facing i18n keys.
const statusKeys = {
  1: 'errors.unexpected',
  2: 'errors.notLoggedIn',
  3: 'errors.invalidRequest',
  4: 'errors.invalidUsername',
  5: 'errors.invalidPassword',
  6: 'errors.registerTooOften',
  7: 'errors.usernameTaken',
  8: 'errors.incorrectCredentials',
  9: 'errors.networkExists',
  10: 'errors.networkNotExists',
  11: 'errors.permissionDenied',
  12: 'errors.registrationDisabled',
  13: 'errors.invalidNetworkName',
  14: 'errors.invalidDhcp',
  15: 'errors.userNotExists',
  16: 'errors.cannotDeleteAdmin',
  17: 'errors.invalidIp',
  18: 'errors.routeExcludeOutOfRange',
  19: 'errors.routeNotExists',
  20: 'errors.deviceNotExists',
  21: 'errors.cannotDeleteOnlineDevice',
  22: 'errors.invalidThreshold',
  23: 'errors.geoDBBusy',
  24: 'errors.geoDBFailed',
  25: 'errors.deviceIpConflict'
}

export const describeStatus = (t, status) => {
  const key = statusKeys[status]
  return key ? t(key) : t('errors.unknown', { code: status })
}
