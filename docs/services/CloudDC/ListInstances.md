# ListInstances

批量查询实例

- 云服务：CloudDC（CloudDC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    optional    string    query    实例 ID。取值可以由多个实例 ID 组成数组，最多支持 100 个 ID，ID 之间用半角逗号（,）隔开，示例：uuid1,uuid2,uuid3。
  --instance_state
    optional    string    query    实例状态
  --limit
    optional    string    query    分页查询时每页行数。最大值为 1000。
    
    默认值：
    当不设置值或设置的值小于 10 时，默认值为 10。
    当设置的值大于 1000 时，默认值为 1000。
  --marker
    optional    string    query    分页游标
  --server_id
    optional    string    query    实例 ID。取值可以由多个服务器 ID 组成数组，最多支持 100 个 ID，ID 之间用半角逗号（,）隔开，示例：uuid1,uuid2,uuid3。与instance_id_set查询条件互斥。
```

## 请求示例

1. 执行 `hcloud CloudDC ListInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudDC ListInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "instance_id": "value",
    "instance_state": "value",
    "limit": "value",
    "marker": "value",
    "server_id": "value"
  }
}
```

```bash
hcloud CloudDC ListInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instances.[N]
    array<string>    查询实例应答
  page_info.next_marker
    string    下一页查询地址
  page_info.previous_marker
    string    上一页查询地址
  page_info.current_count
    integer    本页返回条目数量
  count
    integer    实例总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "instances": [
    {
      "created_at": "string",
      "description": "string",
      "error": {
        "error_code": "iMetal.00004000",
        "error_msg": "error message",
        "error_type": "create_instance_error"
      },
      "id": "01939592-e8fe-7d9b-9332-4589486377a4",
      "image": {
        "id": "string",
        "name": "string",
        "os_type": "Linux"
      },
      "launched_at": "string",
      "metadata": [
        {
          "k1": "v1"
        }
      ],
      "name": "string",
      "network_interfaces": [
        {
          "ipv4_address": "26.151.241.138",
          "subnet_id": "696e4af7-e788-4dda-9866-61dcd30e0b88"
        }
      ],
      "operation_state": "install-processing",
      "server_id": "01939592-e8fe-7d9b-9332-4589486377a4",
      "state": "pending",
      "tags": [
        {
          "key": "tag key",
          "value": "tag value"
        }
      ],
      "updated_at": "string",
      "user_data": "IyEvYmluL2Jhc2gKZWNobyAncm9vdDokNiQ1bFdCTlZzWCQvaHBDTlJ2YzVhalJ0Um9ZdmdDODIyVmFlOEEuVGtiLkhUNEFJMFNBUGVRZHVtbU1PcENUWTRSZ21lbGx3YWJnc0Q1di9kcWJhRWFRTHdpQmdveTRvLycgfCBjaHBhc3N3ZCAtZTs=",
      "vpc_id": "string"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "01939592-e8fe-7d9b-9332-d58948637755",
    "previous_marker": "01939592-e8fe-7d9b-9332-4589486377a4"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "iMetal.00004000",
  "error_msg": "error message"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
