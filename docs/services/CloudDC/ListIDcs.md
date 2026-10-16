# ListIDcs

查询 IDC 列表

- 云服务：CloudDC（CloudDC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/idcs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    required    string    query    区域
  --limit
    optional    string    query    分页大小，取值范围为[1,2000]，默认2000
  --marker
    optional    string    query    上一页数据的最后一条记录id
  --order
    optional    string    query    排序升、降序
```

## 请求示例

1. 执行 `hcloud CloudDC ListIDcs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudDC ListIDcs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "marker": "value",
    "order": "value",
    "region": "value"
  }
}
```

```bash
hcloud CloudDC ListIDcs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  idcs.[N].name
    string    -
  idcs.[N].irack_num
    integer    -
  idcs.[N].id
    string    -
  idcs.[N].region
    string    -
  idcs.[N].description
    string    -
  page_info.next_marker
    string    下一页查询地址
  page_info.previous_marker
    string    上一页查询地址
  page_info.current_count
    integer    本页返回条目数量
  count
    integer    机房总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 0,
  "idcs": [
    {
      "description": "string",
      "id": "string",
      "irack_num": 0,
      "name": "string",
      "region": "string"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "01939592-e8fe-7d9b-9332-d58948637755",
    "previous_marker": "01939592-e8fe-7d9b-9332-4589486377a4"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
