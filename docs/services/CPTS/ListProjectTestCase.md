# ListProjectTestCase

查询用例树

- 云服务：CPTS（CPTS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/test-suites/{{test_suite_id}}/directory`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --test_suite_id
    required    integer    path    测试工程id
```

## 请求示例

```bash
hcloud CPTS ListProjectTestCase --cli-profile=profileName --project_id=value --test_suite_id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    string    状态码
  message
    string    描述
  directory.[N].id
    integer    id
  directory.[N].name
    string    名称
  directory.[N].status
    integer    状态（0：已删除，1：启用，2：停用）
  directory.[N].create_time
    string    创建时间
  directory.[N].update_time
    string    更新时间
  directory.[N].parent_id
    integer    父id
  directory.[N].type
    integer    类型（1：目录，2：用例）
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "directory": [
    {
      "create_time": "2022-09-02T11:12:04.308643+08:00",
      "id": 57667,
      "name": "directory1",
      "parent_id": 0,
      "status": 1,
      "type": 1,
      "update_time": "2022-09-02T11:12:04.315547+08:00"
    }
  ],
  "message": "success"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
