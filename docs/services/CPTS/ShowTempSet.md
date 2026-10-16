# ShowTempSet

查询事务集

- 云服务：CPTS（CPTS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/all-templates/{{test_suite_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --test_suite_id
    required    integer    path    测试工程id
  --limit
    optional    integer    query    查询数量
  --offset
    optional    integer    query    查询偏移
```

## 请求示例

```bash
hcloud CPTS ShowTempSet --cli-profile=profileName --project_id=value --test_suite_id=1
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
  temps.[N].description
    string    描述
  temps.[N].id
    integer    事务id
  temps.[N].is_quoted
    boolean    是否被引用
  temps.[N].name
    string    事务名称
  temps.[N].temp_type
    integer    事务类型（已弃用，兼容性保留）
  temps.[N].update_time
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "message": "success",
  "temps": [
    {
      "description": "",
      "id": 114448,
      "is_quoted": false,
      "name": "temp1",
      "temp_type": 0,
      "update_time": "2022-07-20T17:49:20.984763+08:00"
    },
    {
      "description": "",
      "id": 115964,
      "is_quoted": false,
      "name": "temp2",
      "temp_type": 0,
      "update_time": "2022-07-20T17:38:12.696491+08:00"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
