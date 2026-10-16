# BatchDetachInternetBandwidth

批量解绑全域公网带宽

- 云服务：GEIP（GEIP）
- 接口版本：v3
- 请求方式：`POST /v3/{{domain_id}}/global-eips/batch-detach-internet-bandwidths`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Apig-AppCode
    required    string    header    the jwt token. get it from API-GW service
  --domain_id
    required    string    path    -
  --global_eips.[N].global_eip_id
    required    string    body    全域弹性公网IP的ID
```

## 请求示例

```bash
hcloud GEIP BatchDetachInternetBandwidth --cli-profile=profileName --X-Apig-AppCode=value --domain_id=value --global_eips.[N].global_eip_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "e308b321-8441-49f0-b698-4c2a0f5d70af"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
