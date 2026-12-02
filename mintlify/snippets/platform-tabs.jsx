export const PlatformTabs = ({ children }) => {
  const [windows, setWindows] = useState(false);
  useEffect(() => {
    setWindows(/Windows/i.test(navigator.userAgent));
  }, []);
  return <Tabs key={String(windows)} defaultTabIndex={windows ? 1 : 0}>{children}</Tabs>;
};
