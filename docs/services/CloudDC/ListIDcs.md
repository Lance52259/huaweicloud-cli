# ListIDcs

查询 IDC 列表

- 云服务：CloudDC（CloudDC）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/idcs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CloudDC ListIDcs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CloudDC ListIDcs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CloudDC ListIDcs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
