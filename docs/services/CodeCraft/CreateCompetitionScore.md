# CreateCompetitionScore

针对在第三方提交作品的场景：第三方服务对作品完成判分后，调用该接口将作品信息及作品得分返回给大赛平台

- 云服务：CodeCraft（CodeCraft）
- 接口版本：v5
- 请求方式：`POST /v5/competitions/score-infos`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CodeCraft CreateCompetitionScore --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeCraft CreateCompetitionScore --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "competition_id": "1000001898",
    "created_time": "2021-05-20 13:45:30",
    "domain_id": "8624ae47cdc646e49e3fed2562c876e4",
    "message": "这是一条描述信息",
    "name": "这是作品名称.zip",
    "note": "这是作品备注信息",
    "score": 66.66,
    "stage_id": "1001",
    "status": "success",
    "user_id": "8624ae47cdc646e49e3fed2562c876e4",
    "works_id": 4056012,
    "works_kind": "zip"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeCraft CreateCompetitionScore --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
