# ShowTags

搜索查询标签分页展示

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/datamap/tags/search`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance
    required    string    header    实例id
  --create_user
    optional    string    body    创建者，用作搜索框筛选
  --end
    optional    string    body    结束时间
  --limit
    optional    integer    body    每页大小
  --name
    optional    string    body    标签名称，用作搜索框筛选
  --offset
    optional    integer    body    页码
  --sort_by
    optional    string    body    根据xx排序
  --sort_order
    optional    string    body    升序/降序
  --start
    optional    string    body    开始时间
  --tag_ids.[N]
    optional    array<string>    body    标签id
  --type
    optional    string    body    类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio ShowTags --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio ShowTags --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "create_user": "string",
    "end": 1681788869816,
    "limit": 10,
    "name": "test11",
    "offset": 1,
    "sort_by": "createTime",
    "sort_order": "desc",
    "start": 1681788869816,
    "tag_ids": [
      {}
    ],
    "type": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio ShowTags --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  limit
    integer    每页大小
  offset
    integer    页码
  count
    integer    查询出来的条数
  quota
    integer    可创建标签数量配额额
  tags.[N].name
    string    -
  tags.[N].description
    string    -
  tags.[N].tag_id
    string    -
  tags.[N].create_time
    integer    -
  tags.[N].update_time
    integer    -
  tags.[N].create_user
    string    -
  tags.[N].domain_id
    string    -
  tags.[N].instance_id
    string    -
  tags.[N].project_id
    string    -
  tags.[N].create_user_id
    string    -
  total
    integer    已创建的标签总条数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "limit": 10,
  "offset": 1,
  "quota": 100,
  "tags": [
    {
      "create_time": 1686383176612,
      "create_user": "ei_dayu_y00321344_01",
      "create_user_id": "0833a573fe80d5401f6dc010a775569a",
      "description": "",
      "domain_id": "0833a5736980d53b0f22c0102ffcbfc0",
      "instance_id": "dd97167b873d4a79b2aad54d4370a3bc",
      "name": "test1123",
      "project_id": "0833a5737480d53b2f25c010dc1a7b88",
      "tag_id": "8a94819c88a43c190188a4452ba40006",
      "update_time": 1686383176612
    }
  ],
  "total": 11
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
