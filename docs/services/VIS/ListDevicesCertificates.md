# ListDevicesCertificates

该接口用于获取所有GB/T28181凭证。

- 云服务：VIS（VIS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/credentials/codes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Project-Id
    optional    string    header    使用AK/SK方式认证时必选，携带项目ID信息。
  --X-Sdk-Date
    optional    string    header    使用AK/SK方式认证时必选，请求的发生时间。
  --limit
    optional    integer    query    返回结果的最大条目数，取值范围为1～1000，必须与offset一起使用。与offset同时缺省时，返回所有结果。该参数适用于所有查询列表的接口。
  --offset
    optional    integer    query    查询的开始位置，取值范围为1～100000，必须与limit一起使用。与limit同时缺省时，返回所有结果。该参数适用于所有查询列表的接口。如果offset超过数据总条数，则结果返回空列表。
  --order_by
    optional    string    query    排序的字段，取值范围。
    - username：用户名。
    - device_id：设备Id。
    - created_at：视频流创建时间。
    - updated_at：最后更新时间。
    
    默认值为created_at，即按照创建时间排序。需要配置offset和limit参数，order_by参数才会生效。
  --sort
    optional    string    query    返回结果的排序规则。
    - ASC：表示升序。
    - DESC：表示降序。
    
    默认为ASC，需要有offset和limit参数，sort参数才会生效。"
  --type
    optional    string    query    根据凭证类型过滤，可选值如下。
    - NORMAL：非匿名，表示当使用该凭证作为设备凭证时，使用凭证指定的username作为用户名。
    - ANONYMOUS：匿名，表示当使用该凭证作为设备凭证时，使用设备的ID作为用户名。
    
    不区分大小写。
  --username
    optional    string    query    根据凭证用户名过滤，支持模糊搜索。
```

## 请求示例

1. 执行 `hcloud VIS ListDevicesCertificates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VIS ListDevicesCertificates --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "order_by": "value",
    "sort": "value",
    "type": "value",
    "username": "value"
  }
}
```

```bash
hcloud VIS ListDevicesCertificates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  username
    string    凭证用户名。
  description
    string    凭证描述。
  type
    string    凭证类型。
  created_at
    string    凭证创建时间。
  updated_at
    string    凭证更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "created_at": "2018-10-12T03:38:24Z",
    "description": "this is for device",
    "type": "normal",
    "updated_at": "2018-10-12T03:38:24Z",
    "username": "0000"
  }
]
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "VIS.0005",
  "error_msg": "Invalid request parameter, offset should be in range [0, 100000]."
}
```

## 常见错误码

该云服务暂无内置错误码数据。
