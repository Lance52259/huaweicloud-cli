# ListMissingIndexDetails

获取缺失索引详情列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/missing-index/get-missing-index-detail-list`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --conditions.[N].field
    optional    string    body    过滤字段
  --conditions.[N].max_value
    optional    number    body    最大值
  --conditions.[N].min_value
    optional    number    body    最小值
  --cur_page
    optional    integer    body    当前页
  --object_name
    optional    string    body    表名称
  --per_page
    optional    integer    body    页大小
  --sort_asc
    optional    boolean    body    排序是否升序
  --sort_field
    optional    string    body    排序字段
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DAS ListMissingIndexDetails --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListMissingIndexDetails --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "conditions": [
      {
        "field": "string",
        "max_value": 0,
        "min_value": 0
      }
    ],
    "cur_page": 1,
    "object_name": "table_name",
    "per_page": 10,
    "sort_asc": true,
    "sort_field": "table_name"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DAS ListMissingIndexDetails --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  detail_list.[N]
    array<object>    索引缺失明细列表
  total
    integer    总数
  collect_time
    integer    采集时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
