# UpdateRepo

更新仓库源信息

- 云服务：UCS（UCS）
- 接口版本：v1
- 请求方式：`PUT /v1/configsets/repos/{{repoid}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --repoid
    required    string    path    仓库id
  --gitRepositorySpec.interval
    optional    string    body    周期性检查仓库更新的时间间隔，格式如 "1m" 表示1分钟
  --gitRepositorySpec.ref.branch
    optional    string    body    用于指定要检出的Git分支。如果未定义其他字段，则默认检出'master'分支。
  --gitRepositorySpec.secretRef.name
    optional    string    body    被引用资源的名称
  --gitRepositorySpec.timeout
    optional    string    body    Git 操作（如克隆）的超时时间，默认60秒
  --gitRepositorySpec.url
    optional    string    body    Git仓库地址
  --name
    optional    string    body    仓库名称
  --namespace
    optional    string    body    所在命名空间
  --repoType
    optional    string    body    仓库类型，包括Bucket、HelmChart、GitRepository、HelmRepository，目前仅支持GitRepository
  --secretInfo.authMode
    optional    string    body    使用的认证模式
  --secretInfo.secret
    optional    object    body    存储了实际认证凭据的Secret
```

## 请求示例

1. 执行 `hcloud UCS UpdateRepo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud UCS UpdateRepo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "gitRepositorySpec": {
      "interval": "value",
      "ref": {
        "branch": "value"
      },
      "secretRef": {
        "name": "value"
      },
      "timeout": "value",
      "url": "value"
    },
    "name": "value",
    "namespace": "value",
    "repoType": "value",
    "secretInfo": {
      "authMode": "value",
      "secret": "value"
    }
  },
  "path": {
    "repoid": "value"
  }
}
```

```bash
hcloud UCS UpdateRepo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  
    object    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
