# ShowPlanJournals

查询某测试计划下的操作历史

- 云服务：Cloudtest（Cloudtest）
- 接口版本：v1
- 请求方式：`GET /v1/projects/{{project_id}}/plans/{{plan_id}}/journals`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --plan_id
    required    string    path    测试计划id，测试计划的唯一标识，长度11-34位字符
  --limit
    required    integer    query    每页显示的条目数量,最大支持200条
  --offset
    required    integer    query    起始偏移量，表示从此偏移量开始查询， offset大于等于0
```

## 请求示例

```bash
hcloud Cloudtest ShowPlanJournals --cli-profile=profileName --project_id=value --plan_id=value --limit=1 --offset=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  [N].project_id
    string    项目id，项目唯一标识，固定长度32位字符
  [N].plan_id
    string    测试计划id
  [N].operate_time
    string    变更时间
  [N].operator.id
    string    对象编号
  [N].operator.name
    string    对象名称
  [N].detail.[N].updated.[N].new_value
    string    变更后的取值
  [N].detail.[N].updated.[N].old_value
    string    变更前的取值
  [N].detail.[N].updated.[N].attribute_type
    string    发生变更的测试计划属性
  [N].detail.[N].added.[N].id
    string    对象编号
  [N].detail.[N].added.[N].name
    string    对象名称
  [N].detail.[N].deleted.[N].id
    string    对象编号
  [N].detail.[N].deleted.[N].name
    string    对象名称
  [N].detail.[N].journalized_type
    string    表明该条变更记录的具体变更类型，例如测试用例（testCase），需求（issue）
  [N].detail.[N].type
    string    表明该条变更记录属于基础信息变更还是资源（需求添加移除、用例添加移除）变更
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
[
  {
    "detail": {
      "added": {
        "id": "5635182179024818a2a6ade51b0233a6",
        "name": "用例1"
      },
      "deleted": {
        "id": "1f78a84eb87e4100970f62a684cd0e07",
        "name": "用例2"
      },
      "journalized_type": "plan",
      "type": "resource/attribute",
      "updated": {
        "new_value": "Tester",
        "old_value": ""
      }
    },
    "operate_time": "2021-07-10",
    "owner": {
      "id": "7b90e408636344328e44bf70bbae8351",
      "name": "Tester"
    },
    "plan_id": "c7c2ddf2ea914164ac6ee76bf11a30ea",
    "project_id": "9b26f58ec29943f681804a6628779a23"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
