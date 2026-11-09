# AddFeature

添加目录信息

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v4/features`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --name
    required    string    body    名称
  --comment
    optional    string    body    备注
  --ignore_duplicate_name
    optional    boolean    body    是否忽略名称重复
  --is_feature
    optional    string    body    是否为特性,1:特性 2:目录
  --number
    optional    string    body    编号
  --owner
    optional    string    body    责任人
  --parent_uri
    optional    string    body    父节点uri
  --project_uuid
    optional    string    body    项目uuid
  --version_uri
    optional    string    body    版本URI
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Cloudtest AddFeature --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Cloudtest AddFeature --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "comment": "备注字段",
    "ignore_duplicate_name": false,
    "is_feature": "1",
    "name": "特性01",
    "number": "特性01",
    "owner": "用户01",
    "parent_uri": "15a9eb8ee74a",
    "project_uuid": "75as2dc32434fyhu9eb8ee74a2s2a474",
    "version_uri": "15a9eb8ee74a"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Cloudtest AddFeature --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    对外时：success|error; 对内时：ok|failed
  result.total
    integer    起始记录数 大于 实际总条数时， 值为0， 分页请求才有此值
  result.value.uri
    string    资源URI
  result.value.type
    string    资源类型
  result.value.author
    string    创建人
  result.value.name
    string    名称
  result.value.rank
    integer    级别
  result.value.owner
    string    责任人
  result.value.frequence
    string    frequence值
  result.value.region
    string    区域
  result.value.last_modifier
    string    最后修改人
  result.value.last_modified
    string    最后修改时间
  result.value.last_modified_timestamp
    integer    修改时间时间戳
  result.value.last_change_time
    string    最后变更时间
  result.value.version_uri
    string    版本URI
  result.value.origin_uri
    string    源资源URI
  result.value.parent_uri
    string    父资源URI
  result.value.parent_path
    string    父资源路径
  result.value.creation_version_uri
    string    创建版本URI
  result.value.creation_date
    string    创建时间
  result.value.creation_date_timestamp
    integer    创建时间时间戳
  result.value.author_name
    string    创建人名称
  result.value.comment
    string    备注
  result.value.number
    string    编号
  result.value.is_feature
    string    是否特性
  result.value.relate_htsm
    string    是否关联特性
  result.value.aw_unique_id
    string    aw id
  result.value.test_mind_id
    string    脑图id
  result.value.test_mind_url
    string    脑图url
  result.value.project_uuid
    string    项目id
  result.value.case_total
    integer    用例总数
  result.value.execd_total
    integer    执行总数
  result.value.is_direct_relation
    boolean    is_direct_relation
  result.value.has_child
    boolean    是否有子特性
  result.reason
    string    业务失败的提示内容，对内接口才有此值
  result.page_size
    integer    -
  result.page_no
    integer    -
  result.has_more
    boolean    -
  error.code
    string    业务失败的错误码
  error.reason
    string    业务失败的提示内容
  request_id
    string    由接口调用方传入，建议使用UUID保证请求的唯一性。
  server_address
    string    对内接口才有此属性
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": {
    "code": "string",
    "reason": "string"
  },
  "request_id": "string",
  "result": {
    "has_more": true,
    "page_no": 0,
    "page_size": 0,
    "reason": "string",
    "total": 0,
    "value": {
      "author": "efdb403066474ab08836b9eeaaa23bca",
      "author_name": "tester",
      "aw_unique_id": "0",
      "case_total": 1,
      "comment": "备注",
      "creation_date": "string",
      "creation_date_timestamp": 1660617231016,
      "creation_version_uri": "001s16gt68e",
      "execd_total": 1,
      "frequence": "fb567305-6c30-4fdc-aa51-b3cc83a96ceb",
      "has_child": true,
      "is_direct_relation": true,
      "is_feature": "1",
      "last_change_time": "string",
      "last_modified": "string",
      "last_modified_timestamp": 1660617231016,
      "last_modifier": "efdb403066474ab08836b9eeaaa23bca",
      "name": "名称",
      "number": "编号",
      "origin_uri": "001rv5i9u14",
      "owner": "责任人",
      "parent_path": "/b6c4288728234a2e804b6df9465d7b5b/001s16gt68e",
      "parent_uri": "001s16gt68e",
      "project_uuid": "7568jtfrc324e15a9eb8ee74a96a474",
      "rank": 1,
      "region": "cn-north-7",
      "relate_htsm": "0",
      "test_mind_id": "saw2aw7x4sjk",
      "test_mind_url": "7ws37623xf20",
      "type": "TestVersion",
      "uri": "001s16gt6q5",
      "version_uri": "001s16gt68e"
    }
  },
  "server_address": "string",
  "status": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
