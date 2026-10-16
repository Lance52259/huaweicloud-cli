# RegisterCompetitionInfo

第三方服务验证用户是否在大赛平台报名、是否组建团队、是否可以提交作品。如果已经报名但是未组建团队，则创建一个虚拟团队，设置为允许提交作品。如果已经组建团队则根据大赛报名截止时间判断是否可以提交作品。返回团队ID、是否可以提交作品

- 云服务：CodeCraft（CodeCraft）
- 接口版本：v5
- 请求方式：`POST /v5/competitions/registrations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --competition_id
    required    string    body    大赛ID，大赛平台提供
  --domain_id
    required    string    body    租户ID
  --stage_id
    required    string    body    大赛阶段ID，大赛平台提供
```

## 请求示例

```bash
hcloud CodeCraft RegisterCompetitionInfo --cli-profile=profileName --competition_id=value --domain_id=value --stage_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_permitted
    boolean    是否允许提交作品，true-允许，false-不允许
  team_id
    string    团队ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_permitted": true,
  "team_id": "2288803"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CC.0001",
  "error_msg": "用户无权操作"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
