# ShowRedisPitrInfo

查询Redis实例指定时间点恢复所占用的存储空间。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/redis/instances/{{instance_id}}/pitr`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释：**
    实例ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud GaussDBforNoSQL ShowRedisPitrInfo --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  storage
    string    **参数解释：**
    查询Redis实例指定时间点恢复所占用的存储空间。单位：GB
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "storage": "10"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
