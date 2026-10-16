# ShowMetricTree

查询指标资产目录树

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/asset/metric-tree`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    DataArts Studio工作空间ID
```

## 请求示例

```bash
hcloud DataArtsStudio ShowMetricTree --cli-profile=profileName --project_id=value --workspace=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  architecture.[N].count
    integer    子指标个数
  architecture.[N].guid
    string    guid
  architecture.[N].name
    string    名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "architecture": [
    {
      "children": [
        {
          "children": null,
          "count": 1,
          "guid": "f31ad3b7-5c54-45e3-8afe-369c43d45438",
          "name": "process_name_second"
        }
      ],
      "count": 0,
      "guid": "64db45a2-38d1-453d-bb13-404dde03fedc",
      "name": "process_name_first"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
