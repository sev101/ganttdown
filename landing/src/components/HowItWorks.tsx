import { FiEdit3, FiTerminal, FiBarChart2 } from 'react-icons/fi';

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
        <h2 className="font-mono text-[28px] leading-[100%] tracking-tightest lg:text-4xl text-base-900 mb-6">
          How it works
        </h2>
        <p className="font-mono text-[16px] leading-[120%] tracking-tightest lg:text-[18px] text-base-400 max-w-2xl">
          Transform your project planning into visual timelines in three simple steps
        </p>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-3 gap-8 lg:gap-12">
        {steps.map((step, index) => {
          const Icon = step.icon;
          return (
            <div 
              key={index}
              className="group relative flex flex-col items-center text-center p-8 rounded-lg border border-base-200 bg-base-50 hover:border-accent-300 transition-all duration-300"
            >
              {/* Step number */}
              <div className="absolute -top-4 flex h-8 w-8 items-center justify-center rounded-full bg-accent-300 text-base-50 font-mono text-[12px] font-bold">
                {index + 1}
              </div>

              {/* Icon */}
              <div className="mb-6 flex h-16 w-16 items-center justify-center rounded-full bg-accent-100 text-accent-300 group-hover:bg-accent-300 group-hover:text-base-50 transition-all duration-300">
                <Icon className="h-8 w-8" />
              </div>

              {/* Content */}
              <h3 className="font-mono text-[18px] leading-[100%] tracking-tightest text-base-900 mb-4">
                {step.title}
              </h3>
              <p className="font-mono text-[14px] leading-[120%] tracking-tightest text-base-400">
                {step.description}
              </p>
            </div>
          );
        })}
      </div>

      {/* Call to action */}
      <div className="mt-20 flex flex-col items-center text-center">
        <div className="inline-block">
          <p className="font-mono text-[14px] leading-[100%] tracking-tight text-base-400 mb-6">
            Ready to get started?
          </p>
          <pre className="bg-base-900 text-base-200 rounded-lg px-6 py-4 font-mono text-[14px]">
            <code>ganttdown tasks.md &gt; chart.svg</code>
          </pre>
        </div>
      </div>
    </section>
  );
}