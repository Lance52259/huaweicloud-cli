# ShowInstanceDatabaseVersion

查询内核版本信息。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/database-version`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --instance_id
    required    string    path    实例ID，严格匹配UUID规则。
```

## 请求示例

```bash
hcloud GaussDB ShowInstanceDatabaseVersion --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  datastore.current_version
    string    当前数据库版本。
  datastore.current_kernel_version
    string    当前数据库内核版本。
  datastore.latest_version
    string    最新数据库版本。
  datastore.latest_kernel_version
    string    最新数据库内核版本。
  upgrade_flag
    boolean    是否可升级。
    - true：是。
    - false：否。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "datastore": {
    "current_kernel_version": "2.0.28.15",
    "current_version": "8.0.22",
    "latest_kernel_version": "2.0.42.230600",
    "latest_version": "8.0.22"
  },
  "upgrade_flag": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
