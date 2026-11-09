# UpdateCompetitionScore

针对在大赛平台提交作品的场景：第三方服务对作品完成判分后，根据作品ID调用该接口将作品分数、作品状态等信息返回给大赛平台

- 云服务：CodeCraft（CodeCraft）
- 接口版本：v5
- 请求方式：`PUT /v5/competitions/scores`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CodeCraft UpdateCompetitionScore --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeCraft UpdateCompetitionScore --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "message": "这是一条描述信息",
    "score": 66.66,
    "status": "success",
    "works_id": 4056012
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeCraft UpdateCompetitionScore --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
