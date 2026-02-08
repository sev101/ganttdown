import React from 'react';

interface ButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: 'primary' | 'secondary' | 'outline';
  size?: 'sm' | 'md' | 'lg';
  href?: string;
  target?: string;
  rel?: string;
}

export default function Button({ 
  variant = 'primary', 
  size = 'md', 
  href, 
  target,
  rel,
  children, 
  className = '', 
  ...props 
}: ButtonProps) {
  const baseClasses = 'inline-flex items-center justify-center font-mono font-normal transition-all duration-200 will-change-transform focus-visible:outline-2 focus-visible:outline-offset-2 disabled:cursor-not-allowed disabled:opacity-50';
  
  const variants = {
    primary: 'bg-accent-300 text-base-50 hover:bg-accent-500 focus-visible:bg-accent-500',
    secondary: 'bg-base-200 text-base-900 hover:bg-base-400 hover:text-base-50 focus-visible:bg-base-400 focus-visible:text-base-50',
    outline: 'border border-base-400 text-base-900 hover:bg-base-400 hover:text-base-50 focus-visible:bg-base-400 focus-visible:text-base-50'
  };

  const sizes = {
    sm: 'h-[25px] px-3 text-[12px] leading-[100%] tracking-tight',
    md: 'h-[31px] px-4 text-[14px] leading-[100%] tracking-tighter',
    lg: 'h-[40px] px-6 text-[16px] leading-[100%] tracking-tightest'
  };

  const classes = `${baseClasses} ${variants[variant]} ${sizes[size]} ${className}`.trim();

  if (href) {
    return (
      <a 
        href={href} 
        target={target}
        rel={rel}
        className={classes}
      >
        {children}
      </a>
    );
  }

  return (
    <button className={classes} {...props}>
      {children}
    </button>
  );
}