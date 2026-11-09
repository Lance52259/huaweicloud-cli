# UpdateIpGroup

更新IP地址组。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`PUT /v1/ip-groups/{{ip_group_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --ip_group_id
    required    string    path    IP地址组ID。
  --ip_group.description
    optional    string    body    IP地址组的描述信息，取值范围：0~255个字符之间，禁止输入字符：<>。
  --ip_group.name
    optional    string    body    IP地址组名称，取值范围：1~64个字符之间，只能由数字、字母、中划线和中文组成。
```

## 请求示例

```bash
hcloud GA UpdateIpGroup --cli-profile=profileName --ip_group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID。
  ip_group.id
    string    IP地址组ID。
  ip_group.name
    string    IP地址组名称。
  ip_group.description
    string    IP地址组描述。
  ip_group.status
    string    配置状态，取值：
    - ACTIVE：运行中
    - PENDING：待定
    - ERROR：错误
    - DELETING：正在删除
  ip_group.ip_list.[N].cidr
    string    IP地址组中的IP网段，cidr格式。
  ip_group.ip_list.[N].description
    string    IP地址组中的IP网段描述。
  ip_group.ip_list.[N].created_at
    string    创建时间。
  ip_group.associated_listeners.[N].listener_id
    string    监听器ID。
  ip_group.associated_listeners.[N].type
    string    访问控制策略类型,即黑名单还是白名单, 取值：
    - BLACK：黑名单
    - WHITE：白名单
  ip_group.created_at
    string    创建时间。
  ip_group.updated_at
    string    更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ip_group": {
    "associated_listeners": [
      {
        "listener_id": "1b11747a-b139-492f-9692-2df0b1c87193",
        "type": "BLACK"
      }
    ],
    "created_at": "2019-01-08T01:21:37.151Z",
    "description": "ip-group description",
    "id": "e8996cd6-28cf-4ff2-951e-fa8ac895a6cd",
    "ip_list": [
      {
        "cidr": "127.0.0.0/24",
        "created_at": "2019-01-08T01:21:37.151Z",
        "description": "cidr description"
      }
    ],
    "name": "ip-group-name",
    "status": "ACTIVE",
    "updated_at": "2019-01-08T01:21:37.151Z"
  },
  "request_id": "ac1bf54f-6a23-4074-af77-800648d25bc8"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
