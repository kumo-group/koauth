export const shouldFollowLoginRedirect = (router, redirect) =>
  typeof redirect === 'string' &&
  redirect !== '' &&
  router.resolve(redirect).name !== 'ForceChangePassword'
