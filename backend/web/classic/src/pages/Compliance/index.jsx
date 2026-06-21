import React, { useEffect, useMemo, useState } from 'react';
import {
  Button,
  Card,
  Checkbox,
  Input,
  Modal,
  Select,
  Space,
  Table,
  Tabs,
  Tag,
  TextArea,
  Typography,
} from '@douyinfe/semi-ui';
import { API, showError, showSuccess } from '../../helpers';

const DOCUMENT_TYPES = [
  { value: 'user_agreement', label: '用户协议' },
  { value: 'privacy_policy', label: '隐私政策' },
  { value: 'ai_disclaimer', label: 'AI 生成内容免责声明' },
  { value: 'minor_protection', label: '未成年人保护提示' },
  { value: 'cross_border_notice', label: '海外模型数据出境提示' },
];

const EMPTY_DOCUMENT = {
  document_type: 'user_agreement',
  version: '',
  title: '',
  content: '',
};

const EMPTY_CHANNEL_PROFILE = {
  channel_id: '',
  provider: '',
  region: '',
  cross_border: true,
  cross_border_notice_required: true,
};

export default function CompliancePage() {
  const [documents, setDocuments] = useState([]);
  const [consents, setConsents] = useState([]);
  const [channelProfiles, setChannelProfiles] = useState([]);
  const [loading, setLoading] = useState(false);
  const [documentModalVisible, setDocumentModalVisible] = useState(false);
  const [editingDocument, setEditingDocument] = useState(null);
  const [documentForm, setDocumentForm] = useState(EMPTY_DOCUMENT);
  const [channelForm, setChannelForm] = useState(EMPTY_CHANNEL_PROFILE);

  const loadData = async () => {
    setLoading(true);
    try {
      const [documentResponse, consentResponse, channelResponse] =
        await Promise.all([
          API.get('/api/compliance/admin/legal/documents'),
          API.get('/api/compliance/admin/consents'),
          API.get('/api/compliance/admin/channels/profiles'),
        ]);
      setDocuments(documentResponse.data?.data || []);
      setConsents(consentResponse.data?.data || []);
      setChannelProfiles(channelResponse.data?.data || []);
    } catch (error) {
      showError(error?.response?.data?.message || '加载合规数据失败');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    loadData();
  }, []);

  const openDocumentModal = (document = null) => {
    setEditingDocument(document);
    setDocumentForm(
      document
        ? {
            document_type: document.document_type,
            version: document.version,
            title: document.title,
            content: document.content,
          }
        : EMPTY_DOCUMENT,
    );
    setDocumentModalVisible(true);
  };

  const saveDocument = async () => {
    if (!documentForm.version || !documentForm.title || !documentForm.content) {
      showError('版本、标题和正文不能为空');
      return;
    }
    try {
      if (editingDocument) {
        await API.put(
          `/api/compliance/admin/legal/documents/${editingDocument.id}`,
          documentForm,
        );
      } else {
        await API.post('/api/compliance/admin/legal/documents', documentForm);
      }
      setDocumentModalVisible(false);
      showSuccess('法律文档已保存');
      loadData();
    } catch (error) {
      showError(error?.response?.data?.message || '保存失败');
    }
  };

  const publishDocument = (document) => {
    Modal.confirm({
      title: '发布新版本',
      content: `发布 ${document.title} ${document.version} 后，旧版同意记录将不再满足最新版要求。`,
      onOk: async () => {
        await API.post(
          `/api/compliance/admin/legal/documents/${document.id}/publish`,
        );
        showSuccess('法律文档已发布');
        loadData();
      },
    });
  };

  const saveChannelProfile = async () => {
    const channelId = Number(channelForm.channel_id);
    if (!Number.isInteger(channelId) || channelId <= 0) {
      showError('请输入有效的渠道 ID');
      return;
    }
    try {
      await API.put(`/api/compliance/admin/channels/${channelId}/profile`, {
        provider: channelForm.provider,
        region: channelForm.region,
        cross_border: channelForm.cross_border,
        cross_border_notice_required:
          channelForm.cross_border_notice_required,
      });
      showSuccess('跨境渠道配置已保存');
      setChannelForm(EMPTY_CHANNEL_PROFILE);
      loadData();
    } catch (error) {
      showError(error?.response?.data?.message || '保存跨境渠道配置失败');
    }
  };

  const documentColumns = useMemo(
    () => [
      { title: '类型', dataIndex: 'document_type' },
      { title: '版本', dataIndex: 'version' },
      { title: '标题', dataIndex: 'title' },
      {
        title: '状态',
        dataIndex: 'status',
        render: (status) => (
          <Tag color={status === 1 ? 'green' : status === 2 ? 'grey' : 'blue'}>
            {status === 1 ? '已发布' : status === 2 ? '已归档' : '草稿'}
          </Tag>
        ),
      },
      {
        title: '操作',
        render: (_, document) => (
          <Space>
            <Button
              size='small'
              disabled={document.status !== 0}
              onClick={() => openDocumentModal(document)}
            >
              编辑
            </Button>
            <Button
              size='small'
              theme='solid'
              disabled={document.status !== 0}
              onClick={() => publishDocument(document)}
            >
              发布
            </Button>
          </Space>
        ),
      },
    ],
    [],
  );

  const consentColumns = [
    { title: '用户 ID', dataIndex: 'user_id' },
    { title: '同意类型', dataIndex: 'consent_type' },
    { title: '版本', dataIndex: 'version' },
    {
      title: '同意时间',
      dataIndex: 'accepted_at',
      render: (value) => new Date(value * 1000).toLocaleString(),
    },
    { title: 'IP', dataIndex: 'ip' },
  ];

  const channelColumns = [
    { title: '渠道 ID', dataIndex: 'channel_id' },
    { title: 'Provider', dataIndex: 'provider' },
    { title: '地区', dataIndex: 'region' },
    {
      title: '跨境',
      dataIndex: 'cross_border',
      render: (value) => <Tag color={value ? 'orange' : 'green'}>{value ? '是' : '否'}</Tag>,
    },
    {
      title: '需要确认',
      dataIndex: 'cross_border_notice_required',
      render: (value) => (value ? '是' : '否'),
    },
  ];

  return (
    <div className='space-y-4 pt-6'>
      <div className='flex items-center justify-between'>
        <div>
          <Typography.Title heading={3}>合规中心</Typography.Title>
          <Typography.Text type='tertiary'>法律文档、同意记录与跨境渠道配置</Typography.Text>
        </div>
        <Button theme='solid' onClick={() => openDocumentModal()}>
          新增法律文档
        </Button>
      </div>

      <Card>
        <Tabs type='line'>
          <Tabs.TabPane tab='法律文档' itemKey='documents'>
            <Table
              rowKey='id'
              columns={documentColumns}
              dataSource={documents}
              loading={loading}
              pagination={false}
            />
          </Tabs.TabPane>
          <Tabs.TabPane tab='用户同意记录' itemKey='consents'>
            <Table
              rowKey='id'
              columns={consentColumns}
              dataSource={consents}
              loading={loading}
              pagination={{ pageSize: 20 }}
            />
          </Tabs.TabPane>
          <Tabs.TabPane tab='跨境渠道' itemKey='channels'>
            <div className='mb-4 grid gap-3 md:grid-cols-3'>
              <Input
                placeholder='渠道 ID'
                value={channelForm.channel_id}
                onChange={(value) =>
                  setChannelForm((current) => ({ ...current, channel_id: value }))
                }
              />
              <Input
                placeholder='Provider，例如 OpenAI'
                value={channelForm.provider}
                onChange={(value) =>
                  setChannelForm((current) => ({ ...current, provider: value }))
                }
              />
              <Input
                placeholder='地区，例如 US'
                value={channelForm.region}
                onChange={(value) =>
                  setChannelForm((current) => ({ ...current, region: value }))
                }
              />
              <Checkbox
                checked={channelForm.cross_border}
                onChange={(event) =>
                  setChannelForm((current) => ({
                    ...current,
                    cross_border: event.target.checked,
                  }))
                }
              >
                跨境渠道
              </Checkbox>
              <Checkbox
                checked={channelForm.cross_border_notice_required}
                onChange={(event) =>
                  setChannelForm((current) => ({
                    ...current,
                    cross_border_notice_required: event.target.checked,
                  }))
                }
              >
                调用前必须确认
              </Checkbox>
              <Button theme='solid' onClick={saveChannelProfile}>
                保存渠道配置
              </Button>
            </div>
            <Table
              rowKey='channel_id'
              columns={channelColumns}
              dataSource={channelProfiles}
              loading={loading}
              pagination={false}
            />
          </Tabs.TabPane>
        </Tabs>
      </Card>

      <Modal
        title={editingDocument ? '编辑法律文档草稿' : '新增法律文档'}
        visible={documentModalVisible}
        onCancel={() => setDocumentModalVisible(false)}
        onOk={saveDocument}
        width={720}
      >
        <div className='space-y-3'>
          <Select
            className='w-full'
            optionList={DOCUMENT_TYPES}
            value={documentForm.document_type}
            onChange={(value) =>
              setDocumentForm((current) => ({ ...current, document_type: value }))
            }
          />
          <Input
            placeholder='版本，例如 2026-06-20'
            value={documentForm.version}
            onChange={(value) =>
              setDocumentForm((current) => ({ ...current, version: value }))
            }
          />
          <Input
            placeholder='标题'
            value={documentForm.title}
            onChange={(value) =>
              setDocumentForm((current) => ({ ...current, title: value }))
            }
          />
          <TextArea
            autosize={{ minRows: 12, maxRows: 20 }}
            placeholder='法律文档正文'
            value={documentForm.content}
            onChange={(value) =>
              setDocumentForm((current) => ({ ...current, content: value }))
            }
          />
        </div>
      </Modal>
    </div>
  );
}
