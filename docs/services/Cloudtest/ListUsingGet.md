# ListUsingGet

查询仪表盘用户的看板

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v2/projects/{{service_id}}/dashboards`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --service_id
    required    string    path    服务id
  --name
    optional    string    query    看板名称，精确匹配
  --page_number
    optional    integer    query    页码
  --page_size
    optional    integer    query    每页数量
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ListUsingGet --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ListUsingGet --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "service_id": "value"
  },
  "query": {
    "name": "value",
    "page_number": 1,
    "page_size": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ListUsingGet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  list.[N].create_time
    integer    创建时间
  list.[N].create_user
    string    创建者
  list.[N].data_type
    string    数据类型：0=用例成功率；1=用例时长
  list.[N].id
    string    唯一ID，主键
  list.[N].name
    string    看板标题
  list.[N].service_id
    string    服务ID
  list.[N].task_ids.[N]
    array<string>    任务ID列表
  list.[N].task_type
    string    任务类型，仅支持持续拨测和冒烟测试
  list.[N].update_time
    integer    修改时间
  list.[N].update_user
    string    修改者
  list.[N].view_type
    string    看板类型：0=折线图；1=散点图；2=饼图
  page_num
    integer    页码
  page_size
    integer    分页大小
  total_page
    integer    总页数
  total_size
    integer    总条数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "list": [
    {
      "create_time": 0,
      "create_user": "string",
      "data_type": "string",
      "id": "string",
      "name": "string",
      "service_id": "string",
      "task_ids": [
        "string"
      ],
      "task_type": "string",
      "update_time": 0,
      "update_user": "string",
      "view_type": "string"
    }
  ],
  "page_num": 1,
  "page_size": 6,
  "total_page": 0,
  "total_size": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
