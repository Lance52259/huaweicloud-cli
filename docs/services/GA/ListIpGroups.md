# ListIpGroups

查询IP地址组列表。

- 云服务：GA（GA）
- 接口版本：v1
- 请求方式：`GET /v1/ip-groups`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --limit
    optional    integer    query    分页查询每页的资源个数。如果不设置，则默认为500。
  --listener_id
    optional    string    query    监听器id,查询监听器绑定的IP地址组时使用该条件,当查询条件带listener_id时，结果中的associated_listeners也只包含该listener的记录
  --marker
    optional    string    query    分页查询的起始的资源ID，表示上一页最后一条查询资源记录的ID。不指定时表示查询第一页。
    必须与limit一起使用。
```

## 请求示例

```bash
hcloud GA ListIpGroups --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID。
  ip_groups.[N].id
    string    IP地址组ID。
  ip_groups.[N].name
    string    IP地址组名称。
  ip_groups.[N].description
    string    IP地址组描述。
  ip_groups.[N].status
    string    配置状态，取值：
    - ACTIVE：运行中
    - PENDING：待定
    - ERROR：错误
    - DELETING：正在删除
  ip_groups.[N].ip_list.[N].cidr
    string    IP地址组中的IP网段，cidr格式。
  ip_groups.[N].ip_list.[N].description
    string    IP地址组中的IP网段描述。
  ip_groups.[N].ip_list.[N].created_at
    string    创建时间。
  ip_groups.[N].associated_listeners.[N].listener_id
    string    监听器ID。
  ip_groups.[N].associated_listeners.[N].type
    string    访问控制策略类型,即黑名单还是白名单, 取值：
    - BLACK：黑名单
    - WHITE：白名单
  ip_groups.[N].created_at
    string    创建时间。
  ip_groups.[N].updated_at
    string    更新时间。
  page_info.next_marker
    string    下一页的marker，为空时表示最后一页。
  page_info.current_count
    integer    当前列表中资源数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ip_groups": [
    {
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
    }
  ],
  "page_info": {
    "current_count": 10,
    "next_marker": "09e86f09-03fc-440e-8132-03f3e149e979"
  },
  "request_id": "ac1bf54f-6a23-4074-af77-800648d25bc8"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
