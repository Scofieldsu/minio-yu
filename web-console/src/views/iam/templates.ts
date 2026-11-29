// 常用策略模板，BUCKET 占位符在插入时替换
export const POLICY_TEMPLATES: Record<string, object> = {
  bucketReadOnly: {
    Version: '2012-10-17',
    Statement: [
      { Effect: 'Allow', Action: ['s3:GetBucketLocation', 's3:ListBucket'], Resource: ['arn:aws:s3:::BUCKET'] },
      { Effect: 'Allow', Action: ['s3:GetObject'], Resource: ['arn:aws:s3:::BUCKET/*'] },
    ],
  },
  bucketReadWrite: {
    Version: '2012-10-17',
    Statement: [
      {
        Effect: 'Allow',
        Action: ['s3:GetBucketLocation', 's3:ListBucket', 's3:ListBucketMultipartUploads'],
        Resource: ['arn:aws:s3:::BUCKET'],
      },
      {
        Effect: 'Allow',
        Action: [
          's3:GetObject',
          's3:PutObject',
          's3:DeleteObject',
          's3:AbortMultipartUpload',
          's3:ListMultipartUploadParts',
        ],
        Resource: ['arn:aws:s3:::BUCKET/*'],
      },
    ],
  },
  bucketWriteOnly: {
    Version: '2012-10-17',
    Statement: [{ Effect: 'Allow', Action: ['s3:PutObject'], Resource: ['arn:aws:s3:::BUCKET/*'] }],
  },
  userHomeDir: {
    Version: '2012-10-17',
    Statement: [
      {
        Effect: 'Allow',
        Action: ['s3:ListBucket'],
        Resource: ['arn:aws:s3:::BUCKET'],
        Condition: { StringLike: { 's3:prefix': ['${aws:username}/*'] } },
      },
      {
        Effect: 'Allow',
        Action: ['s3:GetObject', 's3:PutObject', 's3:DeleteObject'],
        Resource: ['arn:aws:s3:::BUCKET/${aws:username}/*'],
      },
    ],
  },
};

export const BUILTIN_POLICIES = ['readonly', 'readwrite', 'writeonly', 'consoleAdmin', 'diagnostics'];

export function renderTemplate(key: string, bucket: string): string {
  const json = JSON.stringify(POLICY_TEMPLATES[key], null, 2);
  return json.split('BUCKET').join(bucket || 'my-bucket');
}

export function formatPolicy(p: unknown): string {
  if (typeof p === 'string') {
    try {
      return JSON.stringify(JSON.parse(p), null, 2);
    } catch {
      return p;
    }
  }
  return JSON.stringify(p ?? { Version: '2012-10-17', Statement: [] }, null, 2);
}

// "a,b" 形式的策略字符串拆成数组
export function splitPolicies(s?: string): string[] {
  return (s ?? '')
    .split(',')
    .map((p) => p.trim())
    .filter(Boolean);
}
