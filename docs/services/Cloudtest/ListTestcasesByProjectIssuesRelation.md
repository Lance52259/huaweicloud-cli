# ListTestcasesByProjectIssuesRelation

查询项目下关联了需求的用例列表

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/issues/testcases/batch-query`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --page_no
    required    integer    body    页码
  --page_size
    required    integer    body    每页数量
```

## 请求示例

```bash
hcloud Cloudtest ListTestcasesByProjectIssuesRelation --cli-profile=profileName --project_id=value --page_no=1 --page_size=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  testcases.[N].uri
    string    用例ID
  testcases.[N].number
    string    用例编号
  testcases.[N].name
    string    用例名称
  testcases.[N].dr_relation_id
    string    工作项id
  testcases.[N].status_code
    string    状态ID
  testcases.[N].status_name
    string    状态名称
  testcases.[N].author
    string    创建人名称
  testcases.[N].author_id
    string    创建人ID
  testcases.[N].owner
    string    处理人名称
  testcases.[N].project_uuid
    string    项目ID
  testcases.[N].creation_date
    string    创建时间
  total_count
    integer    用例总数
  page_no
    integer    页码
  page_size
    integer    每页数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_no": 1,
  "page_size": 10,
  "testcases": [
    {
      "author": "张三",
      "author_id": "3025af8aafd34e909f27387726c4edfa",
      "creation_date": "2021-01-01 00:00:00",
      "dr_relation_id": "7611401",
      "name": "样例接口用例",
      "number": "1",
      "owner": "张三",
      "project_uuid": "0000dbab7df44231a72bfa25a1259c73",
      "status_code": "0",
      "status_name": "新建",
      "uri": "001s16gt6q5"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
