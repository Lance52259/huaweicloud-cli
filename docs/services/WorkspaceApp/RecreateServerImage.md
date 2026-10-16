# RecreateServerImage

构建云应用镜像。
* 只允许对状态为 `实例正常运行`、`镜像任务结束` 的实例构建云应用镜像。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/image-servers/{{server_id}}/actions/recreate-image`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    镜像实例唯一标识。
  --name
    required    string    body    镜像名称，名称需满足如下规则:
    * 首尾字符不能为空格。
    * 长度范围1～128个字符。
    * 只允许3种字符，英文大小写，数字，特殊字符包含-、.、_、空格和中文。
  --description
    optional    string    body    镜像描述，描述需满足如下规则:
    * 首字符不能为空格。
    * 长度范围0～1024个字符。
    * 支持字母、数字、中文。
    * 不支持回车、<、 >字符。
  --enterprise_project_id
    optional    string    body    **⚠ : 此属性是预留字段，不需要传值，目前镜像产物默认属于default企业项目**
    镜像所属的企业项目ID，默认属于default企业项目。
    关于企业项目ID的获取及企业项目特性的详细信息，请参考“[企业中心总览](https://support.huaweicloud.com/zh-cn/usermanual-em/zh-cn_topic_0123692049.html)”。
  --execute_sysprep
    optional    boolean    body    是否执行系统封装步骤。
```

## 请求示例

1. 执行 `hcloud WorkspaceApp RecreateServerImage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp RecreateServerImage --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "enterprise_project_id": "value",
    "execute_sysprep": true,
    "name": "value"
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp RecreateServerImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "697354472828968960"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
