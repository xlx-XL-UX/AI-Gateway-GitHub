import React, { useContext } from 'react';
import { StatusContext } from '../../context/Status';

const InternalTestBanner = ({ className = '' }) => {
  const [statusState] = useContext(StatusContext);
  const status = statusState?.status || {};
  if (!status.internal_test_mode) return null;

  return (
    <div
      role='status'
      className={`border border-amber-400/40 bg-amber-500/10 px-4 py-2 text-center text-sm font-medium text-amber-600 dark:text-amber-300 ${className}`}
    >
      {status.internal_test_notice || '内部测试版，仅限受邀用户使用'}
    </div>
  );
};

export default InternalTestBanner;
