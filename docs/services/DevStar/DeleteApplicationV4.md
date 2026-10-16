# DeleteApplicationV4

根据应用Id删除应用，并可以选择删除其关联的代码仓、流水线资源

- 云服务：DevStar（DevStar）
- 接口版本：v1
- 请求方式：`DELETE /v4/applications/{{application_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --application_id
    required    string    path    应用id
  --is_delete_repository
    optional    boolean    query    是否删除代码仓
  --pipeline_ids
    optional    string    query    删除流水线ID,多流水线逗号隔开
```

## 请求示例

```bash
hcloud DevStar DeleteApplicationV4 --cli-profile=profileName --application_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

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
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "DEVSTAR.1037",
  "error_msg": "应用不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
