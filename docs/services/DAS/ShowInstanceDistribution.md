# ShowInstanceDistribution

获取实例分布

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/tenant-panel/get-instance-distr`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --engine_type
    optional    string    query    数据库引擎类型
```

## 请求示例

```bash
hcloud DAS ShowInstanceDistribution --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    总数
  engine_distribution.[N].engine_type
    string    数据库类型
  engine_distribution.[N].total
    integer    总数
  engine_distribution.[N].instance_infos.[N].status
    string    实例状态
  engine_distribution.[N].instance_infos.[N].num
    integer    实例数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
