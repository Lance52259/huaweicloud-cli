# ListMajorVersionFeature

查询版本支持特性。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/major-version-feature`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。
  --single
    required    boolean    query    是否是单机版。
  --version
    required    string    query    版本，例如：2022_SE, 2022_EE, 2022_WEB。
```

## 请求示例

```bash
hcloud RDS ListMajorVersionFeature --cli-profile=profileName --project_id=value --single=true --version=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "support_always_on": false,
  "support_file_stream": true,
  "support_read_only": false,
  "support_recover_version": [
    "2022_SE",
    "2022_EE"
  ],
  "support_tde": true,
  "support_upgrade_version": [
    "2022_EE"
  ],
  "version": "2022_SE"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
