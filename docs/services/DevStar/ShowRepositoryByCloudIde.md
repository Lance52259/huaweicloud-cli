# ShowRepositoryByCloudIde

使用 CloudIDE 实例打开应用代码。CloudIDE会保存用户项目数据，相同用户使用同一个CloudIDE，使用要求：
- 用户需为登录状态。
- 拥有仓库权限。


- 云服务：DevStar（DevStar）
- 接口版本：v1
- 请求方式：`GET /v1/repositories/{{repository_id}}/show/cloudide`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言类型 中文:zh-cn 英文:en-us
  --repository_id
    required    string    path    仓库id。
  --repository_ssh_url
    required    string    query    仓库下载地址。
  --is_free
    optional    boolean    query    是否创建 CloudIDE 免费实例链接，true表示创建一个 CloudIDE 免费实例链接，false表示创建一个 CloudIDE 收费实例链接。
  --is_open_last
    optional    boolean    query    是否打开上一次的工作空间，true表示打开上一次工作空间，如果没有上一次工作空间会返回空，false代表打开一个全新的工作空间。
  --region_id
    optional    string    query    区域ID，目前仅支持北京四：cn-north-4及北京一：cn-north-1。
  --space_prefix
    optional    string    query    工作空间名称前缀，仅在is_open_last为false时生效，由用户自定义，支持大小写字母、中文、_、-，长度1-256。
```

## 请求示例

1. 执行 `hcloud DevStar ShowRepositoryByCloudIde --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DevStar ShowRepositoryByCloudIde --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "repository_id": "value"
  },
  "query": {
    "is_free": true,
    "is_open_last": true,
    "region_id": "value",
    "repository_ssh_url": "value",
    "space_prefix": "value"
  }
}
```

```bash
hcloud DevStar ShowRepositoryByCloudIde --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  url
    string    CloudIde打开链接:https://xxx/cloudide/loading?instanceId=xxx&scmUrl=xxx
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "url": "https://***/cloudide/loading?instanceId=xxx\u0026scmUrl=xxx"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVSTAR.1001",
  "error_msg": "repository_id : 非法参数"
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
  "error_code": "DEVSTAR.1038",
  "error_msg": "仓库不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
