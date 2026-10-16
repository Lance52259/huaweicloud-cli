# ShowProject

查询工程

- 云服务：CPTS（CPTS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/test-suites/{{test_suite_id}}`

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
hcloud CPTS ShowProject --cli-profile=profileName --project_id=value --test_suite_id=1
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
  project.create_time
    string    创建时间
  project.description
    string    描述
  project.group
    string    租户id（domain_id）
  project.id
    integer    工程id
  project.name
    string    工程名称
  project.source
    integer    来源（0-PerfTest；2-CloudTest）
  project.update_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "message": "success",
  "project": {
    "create_time": "2022-01-18T15:20:42.373585+08:00",
    "description": "",
    "group": "e061922ca2684c1e9c761df238826261",
    "id": 122025,
    "name": "工程名称",
    "source": 0,
    "update_time": "2022-01-20T14:11:21.719585+08:00"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
