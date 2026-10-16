# UpdateCompetitionScore

针对在大赛平台提交作品的场景：第三方服务对作品完成判分后，根据作品ID调用该接口将作品分数、作品状态等信息返回给大赛平台

- 云服务：CodeCraft（CodeCraft）
- 接口版本：v5
- 请求方式：`PUT /v5/competitions/scores`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --score
    required    number    body    作品分数，作品状态为failed时传-1，计算长度时包括小数点，小数点后面最多保留四位
  --status
    required    string    body    作品状态success|failed。判题时，需要对上传作品进行检查，当作品不符合要求时，应该返回failed，并将提示信息通过 message显示出来
  --works_id
    required    integer    body    作品ID，大赛平台提供，可以通过接口[ListCompetitionWorks](https://apiexplorer.developer.huaweicloud.com/apiexplorer/doc?product=CodeCraft&api=ListCompetitionWorks)查询作品ID
  --message
    optional    string    body    作品描述信息
```

## 请求示例

1. 执行 `hcloud CodeCraft UpdateCompetitionScore --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeCraft UpdateCompetitionScore --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "message": "value",
    "score": 1,
    "status": "value",
    "works_id": 1
  }
}
```

```bash
hcloud CodeCraft UpdateCompetitionScore --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CC.0002",
  "error_msg": "作品不存在"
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
