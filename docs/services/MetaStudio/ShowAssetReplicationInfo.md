# ShowAssetReplicationInfo

当需要将资产从A Region复制到B Region时，先要在A Region调用该接口用于查询资产复制信息。

- 云服务：MetaStudio（MetaStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/digital-assets/{{asset_id}}/replication-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-App-UserId
    optional    string    header    第三方用户ID。不允许输入中文。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
    
    格式为(YYYYMMDD'T'HHMMSS'Z')。
  --asset_id
    required    string    path    资产ID。
```

## 请求示例

```bash
hcloud MetaStudio ShowAssetReplicationInfo --cli-profile=profileName --project_id=value --asset_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  asset_id
    string    资产ID。
  asset_info
    string    加密后的资产信息。
  encryption_info.algorithm
    string    加密算法
  encryption_info.key_id
    string    秘钥id
  encryption_info.iv
    string    初始化向量
  expire_time
    integer    过期时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "asset_id": "8cb2f48a2cb006154794741933421100",
  "asset_info": "qKasfMo0EUrwSd7j:fR0...",
  "encryption_info": {
    "algorithm": "AES128_GCM",
    "iv": "qKasfMo0EUrwSd7j",
    "key_id": 1
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "MSS.00000003",
  "error_msg": "Invalid parameter"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
