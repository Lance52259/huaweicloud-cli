# ShowAvailableAz

查询可创建密码服务集群的可用区列表

- 云服务：CPCS（CPCS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/dew/cpcs/az`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud CPCS ShowAvailableAz --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  availability_zone.[N].id
    string    可用区ID
  availability_zone.[N].display_name
    string    显示名称
  availability_zone.[N].locales.en-us
    string    英文
  availability_zone.[N].locales.zh-cn
    string    中文
  availability_zone.[N].type
    string    类型
  availability_zone.[N].region_id
    string    局点ID
  availability_zone.[N].status
    string    状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "availability_zone": [
    {
      "display_name": "test-az",
      "id": "test-az",
      "locales": {
        "en-us": "test-az",
        "zh-cn": "test-az"
      },
      "region_id": "test-region",
      "status": "Running",
      "type": "Dedicated"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
