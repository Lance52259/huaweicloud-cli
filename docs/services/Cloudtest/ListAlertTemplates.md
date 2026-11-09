# ListAlertTemplates

查询告警模板

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v1/projects/{{service_id}}/alert-templates`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --service_id
    required    string    path    服务id
  --name
    optional    string    query    模板名称
  --pageNum
    optional    integer    query    当前页数
  --pageSize
    optional    integer    query    每页数量
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest ListAlertTemplates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest ListAlertTemplates --skeleton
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
    "pageNum": 1,
    "pageSize": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest ListAlertTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  end_row
    integer    当前页面最后一个元素在数据库中的行号
  has_next_page
    boolean    是否有下一页
  has_previous_page
    boolean    是否有前一页
  is_first_page
    boolean    是否为第一页
  is_last_page
    boolean    是否为最后一页
  list.[N].alertLevels.[N].alert_channel.[N]
    array<string>    告警渠道列表
  list.[N].alertLevels.[N].alertGroups.[N].dingTalkHookUrl
    string    -
  list.[N].alertLevels.[N].alertGroups.[N].group_name
    string    告警组名称
  list.[N].alertLevels.[N].alertGroups.[N].id
    string    告警组ID
  list.[N].alertLevels.[N].alertGroups.[N].weChatWorkHookUrl
    string    -
  list.[N].alertLevels.[N].alertGroups.[N].weLinkGroupNo
    string    -
  list.[N].alertLevels.[N].alertTemplateId
    string    告警模板ID
  list.[N].alertLevels.[N].alertTimes
    integer    告警次数
  list.[N].create_time
    string    创建时间
  list.[N].create_user
    string    创建人
  list.[N].id
    string    唯一ID，主键
  list.[N].name
    string    告警模板名称
  list.[N].remarks
    string    备注
  list.[N].test_service_id
    string    服务ID
  list.[N].update_time
    string    创建时间
  list.[N].update_user
    string    更新人
  navigate_first_page
    integer    导航条上的第一页
  navigate_last_page
    integer    导航条上的最后一页
  navigate_pages
    integer    导航页码数
  navigatepage_nums.[N]
    array<integer>    所有导航页号
  next_page
    integer    下一页
  page_num
    integer    当前页
  page_size
    integer    每页的数量
  pages
    integer    总页数
  pre_page
    integer    前一页
  size
    integer    当前页的数量
  start_row
    integer    当前页面第一个元素在数据库中的行号
  total
    integer    总条数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n    \"status\": \"ok\",\n    \"result\": {\n        \"pageNo\": 1,\n        \"pageSize\": 10,\n        \"totalPage\": 1,\n        \"totalSize\": 5,\n        \"pageList\": [\n            {\n                \"id\": \"c5cce9a476ec45ce96d5292b66a78b89\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"createUser\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"createTime\": 1659767211000,\n                \"updateUser\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"updateTime\": 1659767211000,\n                \"name\": \"555\",\n                \"remarks\": \"444\"\n            },\n            {\n                \"id\": \"053c4d37af6949e5a59978ed13cd7ca4\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"createUser\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"createTime\": 1649663763000,\n                \"updateUser\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"updateTime\": 1649663797000,\n                \"name\": \"撒旦法\",\n                \"remarks\": \"\"\n            },\n            {\n                \"id\": \"e5f82ae61e3541b0860b533801093269\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"createUser\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"createTime\": 1647574513000,\n                \"updateUser\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"updateTime\": 1647574513000,\n                \"name\": \"站内信\",\n                \"remarks\": \"\"\n            },\n            {\n                \"id\": \"43d186a7d3a14b0a88a2b57af124d725\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"createUser\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"createTime\": 1645610504000,\n                \"updateUser\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"updateTime\": 1646911320000,\n                \"name\": \"liuyu-alert-template\",\n                \"remarks\": \"\"\n            },\n            {\n                \"id\": \"1a526616b5c74119ba700422bc495829\",\n                \"testServiceId\": \"149b7214f4cd43b782b6f4b7cb091a3e\",\n                \"createUser\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"createTime\": 1645495644000,\n                \"updateUser\": \"efdb403066474ab08836b9eeaaa23bca\",\n                \"updateTime\": 1647144435000,\n                \"name\": \"默认告警模板\",\n                \"remarks\": \"自动创建\"\n            }\n        ]\n    }\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
