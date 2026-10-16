# ListTaskCases

获取任务关联的用例列表

- 云服务：CPTS（CPTS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/test-suites/{{test_suit_id}}/tasks/{{task_id}}/test-cases`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --task_id
    required    integer    path    任务id
  --test_suit_id
    required    integer    path    工程id
```

## 请求示例

```bash
hcloud CPTS ListTaskCases --cli-profile=profileName --project_id=value --task_id=1 --test_suit_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    响应码
  message
    string    响应消息
  test_cases.[N].id
    integer    用例id
  test_cases.[N].name
    string    用例名称
  test_cases.[N].status
    integer    状态（0-已删除；1-启用；2-停用；）
  test_cases.[N].create_time
    string    创建时间
  test_cases.[N].update_time
    string    更新时间
  test_cases.[N].parent_id
    integer    所属目录id
  test_cases.[N].type
    integer    类型（1-目录；2-用例；）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "message": "string",
  "test_cases": [
    {
      "create_time": "2023-04-20T15:57:00.347632+08:00",
      "id": 447997,
      "name": "样本用例",
      "parent_id": 174582,
      "status": 1,
      "type": 0,
      "update_time": "2023-04-20T15:57:00.45281+08:00"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
