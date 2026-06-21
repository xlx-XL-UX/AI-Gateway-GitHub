import React, { useCallback, useContext, useEffect, useMemo, useState } from 'react';
import { Button, Checkbox, Modal, Spin, Typography } from '@douyinfe/semi-ui';
import { API, showError, showSuccess } from '../../helpers';
import { UserContext } from '../../context/User';

const REQUIRED_LEGAL_TYPES = new Set([
  'user_agreement',
  'privacy_policy',
  'ai_disclaimer',
]);

const TYPE_LABELS = {
  user_agreement: '用户协议',
  privacy_policy: '隐私政策',
  ai_disclaimer: 'AI 生成内容免责声明',
  cross_border_notice: '海外模型数据出境提示',
};

export default function ComplianceConsentGuard() {
  const [userState] = useContext(UserContext);
  const [documents, setDocuments] = useState([]);
  const [pendingTypes, setPendingTypes] = useState([]);
  const [checked, setChecked] = useState({});
  const [loading, setLoading] = useState(false);
  const [submitting, setSubmitting] = useState(false);

  const loadConsentState = useCallback(async (mode = 'legal') => {
    if (!userState?.user?.id) return;
    setLoading(true);
    try {
      const [documentResponse, statusResponse] = await Promise.all([
        API.get('/api/compliance/legal/current', { skipErrorHandler: true }),
        API.get('/api/compliance/consents/status', { skipErrorHandler: true }),
      ]);
      const currentDocuments = documentResponse.data?.data || [];
      const statuses = statusResponse.data?.data || [];
      const required = statuses
        .filter((item) => !item.accepted)
        .filter((item) =>
          mode === 'cross_border'
            ? item.consent_type === 'cross_border_notice'
            : REQUIRED_LEGAL_TYPES.has(item.consent_type),
        )
        .map((item) => item.consent_type);
      setDocuments(currentDocuments);
      setPendingTypes(required);
      setChecked({});
    } catch (error) {
      showError(error?.response?.data?.message || '加载合规文档失败');
    } finally {
      setLoading(false);
    }
  }, [userState?.user?.id]);

  useEffect(() => {
    if (userState?.user?.id) {
      loadConsentState('legal');
    } else {
      setPendingTypes([]);
    }
  }, [userState?.user?.id, loadConsentState]);

  useEffect(() => {
    const handleRequired = (event) => {
      const code = event?.detail?.code;
      loadConsentState(
        code === 'NEED_ACCEPT_CROSS_BORDER_NOTICE' ? 'cross_border' : 'legal',
      );
    };
    window.addEventListener('new-api:compliance-required', handleRequired);
    return () =>
      window.removeEventListener('new-api:compliance-required', handleRequired);
  }, [loadConsentState]);

  const pendingDocuments = useMemo(
    () =>
      pendingTypes
        .map((type) => documents.find((document) => document.document_type === type))
        .filter(Boolean),
    [documents, pendingTypes],
  );

  const allChecked =
    pendingDocuments.length > 0 &&
    pendingDocuments.every((document) => checked[document.document_type]);

  const acceptDocuments = async () => {
    if (!allChecked) return;
    setSubmitting(true);
    try {
      await API.post('/api/compliance/consents', {
        consents: pendingDocuments.map((document) => ({
          consent_type: document.document_type,
          version: document.version,
        })),
      });
      setPendingTypes([]);
      setChecked({});
      showSuccess('合规确认已记录，请重新发起刚才的操作');
    } catch (error) {
      showError(error?.response?.data?.message || '提交合规确认失败');
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <Modal
      title={
        pendingTypes.includes('cross_border_notice')
          ? '海外模型数据出境确认'
          : '使用前请确认法律文件'
      }
      visible={pendingTypes.length > 0}
      closable={false}
      maskClosable={false}
      width={720}
      footer={
        <Button
          theme='solid'
          type='primary'
          loading={submitting}
          disabled={!allChecked || loading}
          onClick={acceptDocuments}
        >
          同意并继续
        </Button>
      }
    >
      <Spin spinning={loading}>
        <div className='space-y-4'>
          {pendingDocuments.map((document) => (
            <section
              key={`${document.document_type}-${document.version}`}
              className='rounded-lg border border-semi-color-border p-4'
            >
              <Typography.Title heading={6} style={{ marginBottom: 8 }}>
                {document.title || TYPE_LABELS[document.document_type]}
                <Typography.Text type='tertiary' size='small' className='ml-2'>
                  {document.version}
                </Typography.Text>
              </Typography.Title>
              <div className='max-h-48 overflow-y-auto whitespace-pre-wrap text-sm leading-6 text-semi-color-text-1'>
                {document.content}
              </div>
              <Checkbox
                className='mt-3'
                checked={Boolean(checked[document.document_type])}
                onChange={(event) =>
                  setChecked((current) => ({
                    ...current,
                    [document.document_type]: event.target.checked,
                  }))
                }
              >
                我已阅读并同意{TYPE_LABELS[document.document_type] || document.title}
              </Checkbox>
            </section>
          ))}
        </div>
      </Spin>
    </Modal>
  );
}
