# ListHostGroupBaseInfos

查询应用下环境基本信息列表。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`GET /v1/applications/{{application_id}}/host-groups/base/infos`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --application_id
    required    string    path    应用id
  --project_uuid
    required    string    query    项目id
  --name
    optional    string    query    按主机集群名称搜索关键字
  --os
    optional    string    query    操作系统：windows|linux
  --page_index
    optional    integer    query    分页页码
  --page_size
    optional    integer    query    分页查询每页条数
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsDeploy ListHostGroupBaseInfos --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy ListHostGroupBaseInfos --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "application_id": "value"
  },
  "query": {
    "name": "value",
    "os": "value",
    "page_index": 1,
    "page_size": 1,
    "project_uuid": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsDeploy ListHostGroupBaseInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    请求成功失败状态
  total
    integer    总数量
  result.[N].name
    string    环境名称
  result.[N].os
    string    操作系统：windows|linux
  result.[N].uuid
    string    环境id
  result.[N].group_id
    string    主机集群id
  result.[N].host_count
    integer    环境下主机数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "group_id": "c51d2173c541496c9561f77ccdacf13e",
      "host_count": 0,
      "name": "新建环境测试权限",
      "os": "linux",
      "uuid": "c51d2173c541496c9561f77ccdacf13e"
    }
  ],
  "status": "success",
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
