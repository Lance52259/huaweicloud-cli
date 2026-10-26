# ListSwitchoverTestRecords

查询倒换测试记录列表，只展示operate_status为COMPELTE的记录。

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/dcaas/switchover-test`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fields.[N]
    optional    array<string>    query    显示字段列表
  --limit
    optional    integer    query    每页返回的个数。
    取值范围：1~2000。
  --marker
    optional    string    query    上一页最后一条资源记录的ID，为空时为查询第一页。
    使用说明：必须与limit一起使用。
  --resource_id.[N]
    optional    array<string>    query    通过RESOURCE-ID过虑倒换测试记录信息
  --sort_dir.[N]
    optional    array<string>    query    返回结果按照升序(asc)或降序(desc)排列，默认为asc
  --sort_key
    optional    string    query    排序字段。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DC ListSwitchoverTestRecords --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC ListSwitchoverTestRecords --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "fields.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "resource_id.[N]": [
      "value1"
    ],
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DC ListSwitchoverTestRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "bb154519fb167f99cdb01b7b9995ad14",
  "switchover_test_records": [
    {
      "end_time": "2023-10-10T10:41:23.000Z",
      "id": "862d61f1-d9ea-4093-ba0e-2b8d415e3ab3",
      "operate_status": "COMPLETE",
      "operation": "shutdown",
      "resource_id": "d0b3329c-0063-470c-b1dc-657656b2e540",
      "resource_type": "virtual_interface",
      "start_time": "2023-10-10T10:41:23.000Z",
      "tenant_id": "de58f033eb664102ba85e4a5db473ca5"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
