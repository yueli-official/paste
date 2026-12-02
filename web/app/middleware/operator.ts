export default defineNuxtRouteMiddleware(async (to) => {
  try {
    const api = usePasteApi();
    const setup = await api.getSetup();
    if (!setup.claimed) return navigateTo("/setup");
    const session = await api.getAdministrationSession();
    if (!session.allowed) throw createError({ statusCode: 403 });
  } catch (cause) {
    const error = createError<{ returnTo?: string }>(cause as Error);
    error.data = { ...error.data, returnTo: to.fullPath };
    error.fatal = true;
    throw error;
  }
});
