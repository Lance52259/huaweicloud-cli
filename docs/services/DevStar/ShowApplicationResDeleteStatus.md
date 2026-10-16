# ShowApplicationResDeleteStatus

根据应用Id查询应用关联的代码仓、流水线删除状态 使用场景：用户删除应用关联的资源（如代码仓、流水线...）后，通过该接口实时查询代码仓、流水线删除状态

- 云服务：DevStar（DevStar）
- 接口版本：v1
- 请求方式：`GET /v1/application-resources/{{application_id}}/delete-status`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言类型 中文:zh-cn 英文:en-us
  --application_id
    required    string    path    应用id
```

## 请求示例

```bash
hcloud DevStar ShowApplicationResDeleteStatus --cli-profile=profileName --application_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  repo_status
    string    代码仓删除状态,deleted:删除成功,failed:删除失败,going:正在删除中
  pipeline_status.[N].name
    string    流水线名称
  pipeline_status.[N].status
    string    流水线删除状态,deleted:删除成功,failed:删除失败,going:正在删除中
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "pipeline_status": [
    {
      "name": "pipeline-74832765768",
      "status": "deleted"
    }
  ],
  "repo_status": "deleted"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVSTAR.1001",
  "error_msg": "application_id : 非法参数"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "DEV.00000001",
  "error_msg": "未识别到用户认证信息"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "DEVSTAR.1034",
  "error_msg": "无操作权限"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
