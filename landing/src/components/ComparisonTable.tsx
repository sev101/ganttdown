'use client';

import { FiCheck, FiX, FiAlertCircle } from 'react-icons/fi';

interface FeatureSupport {
  ganttdown: 'full' | 'none' | 'partial';
  mermaid: 'full' | 'none' | 'partial';
  excel: 'full' | 'none' | 'partial';
  pmTools: 'full' | 'none' | 'partial';
}

interface Feature {
  name: string;
  support: FeatureSupport;
}

const FEATURES: Feature[] = [
  {
    name: 'Markdown-native',
    support: {
      ganttdown: 'full',
      mermaid: 'partial',
      excel: 'none',
      pmTools: 'none',
    },
  },
  {
    name: 'CI/CD friendly',
    support: {
      ganttdown: 'full',
      mermaid: 'full',
      excel: 'none',
      pmTools: 'none',
    },
  },
  {
    name: 'Dependency validation',
    support: {
      ganttdown: 'full',
      mermaid: 'none',
      excel: 'none',
      pmTools: 'partial',
    },
  },
  {
    name: 'Version control',
    support: {
      ganttdown: 'full',
      mermaid: 'partial',
      excel: 'none',
      pmTools: 'none',
    },
  },
];

const TOOLS = ['Ganttdown', 'Mermaid', 'Excel', 'PM Tools'] as const;

function getIcon(support: 'full' | 'none' | 'partial') {
  switch (support) {
    case 'full':
      return <FiCheck className="h-5 w-5 text-green-600" />;
    case 'partial':
      return <FiAlertCircle className="h-5 w-5 text-yellow-600" />;
    case 'none':
      return <FiX className="h-5 w-5 text-red-600" />;
  }
}

export default function ComparisonTable() {
  return (
    <section className="mx-auto w-full max-w-7xl px-4 lg:px-9 py-20 lg:py-32 bg-base-50">
      <div className="flex flex-col items-center text-center mb-16">
        <h2 className="font-sans text-[32px] leading-[100%] tracking-tightest lg:text-[48px] text-base-900 mb-6">
          Compare with alternatives
        </h2>
        <p className="font-sans text-[14px] leading-[150%] tracking-tight lg:text-[16px] text-base-400 max-w-2xl">
          See how Ganttdown stacks up against other project planning tools
        </p>
      </div>

      <div className="overflow-x-auto">
        <table className="w-full border-collapse bg-white rounded-lg shadow-sm border border-base-200">
          <thead>
            <tr className="border-b border-base-200">
              <th className="px-6 py-4 text-left align-middle font-sans text-[14px] font-semibold tracking-tight text-base-900 uppercase">
                Feature
              </th>
              {TOOLS.map((tool) => (
                <th
                  key={tool}
                  className={`px-6 py-4 align-middle font-sans text-[14px] font-semibold tracking-tight text-base-900 uppercase ${
                    tool === 'Ganttdown' ? 'bg-accent-300/10' : ''
                  }`}
                >
                  <div className="flex items-center justify-center">
                    <span className="text-center">{tool}</span>
                  </div>
                </th>
              ))}
            </tr>
          </thead>
          <tbody>
            {FEATURES.map((feature, index) => (
              <tr
                key={feature.name}
                className={`border-b border-base-100 ${
                  index % 2 === 0 ? 'bg-base-50' : 'bg-white'
                }`}
              >
                <td className="px-6 py-4 align-middle font-sans text-[15px] font-medium tracking-tight text-base-900">
                  {feature.name}
                </td>
                <td className="px-6 py-4 align-middle bg-accent-300/5">
                  <div className="flex items-center justify-center">
                    {getIcon(feature.support.ganttdown)}
                  </div>
                </td>
                <td className="px-6 py-4 align-middle">
                  <div className="flex items-center justify-center">
                    {getIcon(feature.support.mermaid)}
                  </div>
                </td>
                <td className="px-6 py-4 align-middle">
                  <div className="flex items-center justify-center">
                    {getIcon(feature.support.excel)}
                  </div>
                </td>
                <td className="px-6 py-4 align-middle">
                  <div className="flex items-center justify-center">
                    {getIcon(feature.support.pmTools)}
                  </div>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <div className="mt-8 flex flex-wrap justify-center gap-6 text-sm text-base-500">
        <div className="flex items-center gap-2">
          <FiCheck className="h-4 w-4 text-green-600" />
          <span>Full support</span>
        </div>
        <div className="flex items-center gap-2">
          <FiAlertCircle className="h-4 w-4 text-yellow-600" />
          <span>Partial support</span>
        </div>
        <div className="flex items-center gap-2">
          <FiX className="h-4 w-4 text-red-600" />
          <span>No support</span>
        </div>
      </div>
    </section>
  );
}
