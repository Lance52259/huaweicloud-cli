# CheckRepositoryDuplicateName

检查仓库名称是否重名
- 校验规则
    同一个项目下的仓库名称不能存在重复,当结果为true时,校验通过,仓库名称可用,否则,校验不通过,当前项目下的仓库名称已存在,不可用
- 必传参数
    project_id,name,region_id

- 云服务：DevStar（DevStar）
- 接口版本：v1
- 请求方式：`POST /v1/check-repository-duplicate-name`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言类型 中文:zh-cn 英文:en-us
  --name
    required    string    query    仓库名称
  --project_id
    required    string    query    项目id
  --region_id
    required    string    query    区域id
```

## 请求示例

```bash
hcloud DevStar CheckRepositoryDuplicateName --cli-profile=profileName --name=value --project_id=value --region_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    boolean    重名校验是否通过,true:校验通过不重名,false:校验不通过重名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": true
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVSTAR.1001",
  "error_msg": "project_id : 非法参数"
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
  "error_code": "DEVSTAR.00001113",
  "error_msg": "项目不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
