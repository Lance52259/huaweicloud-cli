# ShowRetrieval

查询公网域名找回请求。

**[公网域名为全局资源，请选择“华北-北京四（cn-north-4）”区域调用。](tag:hws)**
**[公网域名为全局资源，请选择“亚太-新加坡（ap-southeast-3）”区域调用。](tag:hws_hk)**

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`GET /v2/retrieval`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --name
    required    string    query    公网域名。
```

## 请求示例

```bash
hcloud DNS ShowRetrieval --cli-profile=profileName --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    找回请求ID。
  zone_name
    string    域名。
  record.host
    string    **参数解释：**
    解析记录的主机记录。
    **取值范围：**
    不涉及。
  record.value
    string    **参数解释：**
    解析记录的记录值。
    **取值范围：**
    不涉及。
  status
    string    找回状态。
    
    取值范围：
    
    PENDING：处理中
    VERIFIED：已验证
    CREATED：已找回
    EXPIRED：已失效
  created_at
    string    创建时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
  updated_at
    string    更新时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2016-11-17T11:56:03.439",
  "id": "a86dba5800434cc6a1bb69d5e86f3ca3",
  "record": {
    "host": "huaweiyunRetrieval",
    "value": "a86dba5800434cc6a1bb69d5e86f3ca3"
  },
  "status": "PENDING",
  "updated_at": "2016-11-17T11:56:03.439",
  "zone_name": "example.com."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
