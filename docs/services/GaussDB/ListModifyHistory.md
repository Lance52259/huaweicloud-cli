# ListModifyHistory

查询参数修改历史。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/configurations/{{configuration_id}}/modify-history`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --configuration_id
    required    string    path    参数组ID。
    
    通过调用[查询实例详情信息](https://support.huaweicloud.com/api-taurusdb/ShowGaussMySqlInstanceInfo.html)接口获取。
    
    请求响应成功后在响应消息体中包含的“configuration_id”的值即为configuration_id值。
  --limit
    optional    integer    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

1. 执行 `hcloud GaussDB ListModifyHistory --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ListModifyHistory --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "configuration_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

```bash
hcloud GaussDB ListModifyHistory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总数。
  histories.[N].parameter_name
    string    参数名称。
  histories.[N].old_value
    string    修改前参数值。
  histories.[N].new_value
    string    修改后参数值。
  histories.[N].update_result
    string    更新结果。
  histories.[N].is_applied
    boolean    是否应用。
    - true：是。
    - false：否。
  histories.[N].updated
    string    修改时间。格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
  histories.[N].applied
    string    应用时间。格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "histories": [
    {
      "applied": "2023-07-10T02:14:28+0000",
      "is_applied": true,
      "new_value": "ON",
      "old_value": "OFF",
      "parameter_name": "binlog_rows_query_log_events",
      "update_result": "SUCCESS",
      "updated": "2023-07-10T02:14:28+0000"
    },
    {
      "applied": "2023-07-10T02:14:28+0000",
      "is_applied": true,
      "new_value": "aes-128-cfb1",
      "old_value": "aes-256-cbc",
      "parameter_name": "block_encryption_mode",
      "update_result": "SUCCESS",
      "updated": "2023-07-10T02:14:28+0000"
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
