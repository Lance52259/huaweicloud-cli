# ShowLatestUpgradableRelease

查询升级版本

- 云服务：CodeArtsIDE（CodeArtsIDE）
- 接口版本：v1
- 请求方式：`GET /v1/release-info/latest`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --os_type
    required    string    query    系统类型
  --sub_product_name
    required    string    query    子产品名称
  --arch
    optional    string    query    CPU架构
```

## 请求示例

```bash
hcloud CodeArtsIDE ShowLatestUpgradableRelease --cli-profile=profileName --os_type=value --sub_product_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.hash
    string    哈希值
  result.available
    boolean    版本是否可用
  result.sub_product_name
    string    子产品名称
  result.version
    string    子产品版本
  result.url
    string    下载链接
  status
    string    状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": {
    "available": true,
    "hash": "xxx",
    "sub_product_name": "ai",
    "url": "https://example.com/codearts/ai/latest/codearts-agent-26.2.11.zip",
    "version": "26.2.11"
  },
  "status": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
