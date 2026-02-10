import Navigation from '@/components/Navigation';
import Hero from '@/components/Hero';
import WhyGanttdown from '@/components/WhyGanttdown';
import FeatureDeepDive from '@/components/FeatureDeepDive';
import HowItWorks from '@/components/HowItWorks';
import LiveDemo from '@/components/LiveDemo';
import ComparisonTable from '@/components/ComparisonTable';
import Footer from '@/components/Footer';

export default function Home() {
  return (
    <div className="flex min-h-screen flex-col">
      <Navigation />
      <main className="flex-1">
        <Hero />
        <WhyGanttdown />
        <HowItWorks />
        <FeatureDeepDive />
        <LiveDemo />
        <ComparisonTable />
      </main>
      <Footer />
    </div>
  );
}
