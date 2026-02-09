import { FiEdit3, FiTerminal, FiBarChart2 } from 'react-icons/fi';
import CodeSnippet from './ui/CodeSnippet';

export default function HowItWorks() {
  const steps = [
    {
      icon: FiEdit3,
      title: "Write Markdown",
      description: "Create tasks using familiar GitHub-Flavored Markdown syntax with checkboxes, dates, and assignees."
    },
    {
      icon: FiTerminal,
      title: "Run Command", 
      description: "Execute the ganttdown CLI tool to parse your markdown and generate visual timelines instantly."
    },
    {
      icon: FiBarChart2,
      title: "Get SVG Chart",
      description: "Receive a beautiful, shareable SVG Gantt chart with dependencies, progress, and timeline."
    }
  ];

  return (
    <section id="how-it-works" className="mx-auto w-full max-w-7xl px-4 lg:px-9 py-20 lg:py-32">
      <div className="flex flex-col items-center text-center mb-16">
        <h2 className="font-sans text-[32px] leading-[100%] tracking-tightest lg:text-[48px] text-base-900 mb-6">
          How it works
        </h2>
        <p className="font-sans text-[14px] leading-[150%] tracking-tight lg:text-[16px] text-base-400 max-w-2xl">
          Transform your project planning into visual timelines in three simple steps
        </p>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-3 gap-8 lg:gap-12">
        {steps.map((step, index) => {
          const Icon = step.icon;
          return (
            <div 
              key={index}
              className="group flex flex-col items-center text-center p-8 pt-6 border border-base-200 bg-base-50 hover:border-accent-300 transition-all duration-300"
            >
              {/* Step number - inside the card */}
              <div className="mb-4 flex h-8 w-8 items-center justify-center bg-accent-300 text-base-50 font-mono text-[12px] font-bold">
                {String(index + 1).padStart(2, '0')}
              </div>

              {/* Icon */}
              <div className="mb-6 flex h-14 w-14 items-center justify-center bg-base-100 text-accent-300 group-hover:bg-accent-300 group-hover:text-base-50 transition-all duration-300">
                <Icon className="h-7 w-7" />
              </div>

              {/* Content */}
              <h3 className="font-sans text-[18px] leading-[120%] tracking-tighter text-base-900 mb-4">
                {step.title}
              </h3>
              <p className="font-sans text-[14px] leading-[160%] tracking-tight text-base-400">
                {step.description}
              </p>
            </div>
          );
        })}
      </div>

      {/* Call to action */}
      <div className="mt-24 flex flex-col items-center text-center">
        <p className="font-mono text-[13px] leading-[100%] tracking-tight text-base-400 mb-8 uppercase">
          Ready to get started?
        </p>
        <div className="inline-block">
          <CodeSnippet code="ganttdown tasks.md > chart.svg" showCopy={false} />
        </div>
      </div>
    </section>
  );
}
