# ShowInstanceEip

查询弹性公网IP。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/eip`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --instance_id
    required    string    path    实例ID。
```

## 请求示例

```bash
hcloud GaussDB ShowInstanceEip --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "bandwidth_id": "2a4b2bc5-2a0a-42df-8f13-2fbe3d8bbbb2",
  "bandwidth_name": "bandwidth-d3f4",
  "bandwidth_share_type": "PER",
  "bandwidth_size": 1,
  "can_enable_public_access": true,
  "create_time": "2024-04-09 13:42:11",
  "id": "45a0ed37-cfa7-4403-8aeb-d720b4e831cf",
  "port_id": "2c02dc5b-a136-4921-b7ad-27e084548616",
  "private_ip_address": "172.16.1.137",
  "profile": {},
  "public_ip_address": "10.83.35.151",
  "status": "ACTIVE",
  "tenant_id": "23a50154cf494ec9ad6883979a12db0a",
  "type": "5_bgp"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
