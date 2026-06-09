export function useCloudStatus() {
  return {
    cloudStatus: null,
    cloudDisabled: false,
    isKnown: true,
    isLoading: false,
    isError: false,
    error: null,
  };
}
