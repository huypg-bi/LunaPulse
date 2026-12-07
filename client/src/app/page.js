import AuthGate from '@/features/auth/AuthGate';
import DashboardScreen from '@/features/dashboard/DashboardScreen';

export default function HomePage() {
  return (
    <AuthGate>
      <DashboardScreen />
    </AuthGate>
  );
}
