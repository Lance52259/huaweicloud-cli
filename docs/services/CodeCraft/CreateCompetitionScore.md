# CreateCompetitionScore

针对在第三方提交作品的场景：第三方服务对作品完成判分后，调用该接口将作品信息及作品得分返回给大赛平台

- 云服务：CodeCraft（CodeCraft）
- 接口版本：v5
- 请求方式：`POST /v5/competitions/score-infos`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --competition_id
    required    string    body    大赛ID，大赛平台提供
  --created_time
    required    string    body    作品创建时间
  --domain_id
    required    string    body    租户ID
  --name
    required    string    body    作品名称，名称最大字符数为75，并且不能有含有特殊符号
  --score
    required    number    body    作品分数，作品状态为failed时传-1，计算长度时包括小数点，小数点后面最多保留四位
  --stage_id
    required    string    body    大赛阶段ID，大赛平台提供
  --status
    required    string    body    作品状态success|failed。判题时，需要对上传作品进行检查，当作品不符合要求时，应该返回failed，并将提示信息通过 message显示出来
  --works_id
    required    integer    body    第三方服务作品ID
  --message
    optional    string    body    作品描述信息
  --note
    optional    string    body    作品备注信息
  --user_id
    optional    string    body    用户ID
  --works_kind
    optional    string    body    作品类型,例如docx、png、zip等
```

## 请求示例

1. 执行 `hcloud CodeCraft CreateCompetitionScore --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeCraft CreateCompetitionScore --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "competition_id": "value",
    "created_time": "value",
    "domain_id": "value",
    "message": "value",
    "name": "value",
    "note": "value",
    "score": 1,
    "stage_id": "value",
    "status": "value",
    "user_id": "value",
    "works_id": 1,
    "works_kind": "value"
  }
}
```

```bash
hcloud CodeCraft CreateCompetitionScore --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  works_id
    string    作品ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "works_id": "1056036"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "CC.0001",
  "error_msg": "用户无权操作"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "CC.0011",
  "error_msg": "系统繁忙"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
