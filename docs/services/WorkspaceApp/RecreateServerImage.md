# RecreateServerImage

构建云应用镜像。
* 只允许对状态为 `实例正常运行`、`镜像任务结束` 的实例构建云应用镜像。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/image-servers/{{server_id}}/actions/recreate-image`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp RecreateServerImage --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp RecreateServerImage --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "Windows Server 2016 OpenOffice",
    "enterprise_project_id": "0",
    "execute_sysprep": true,
    "name": "Windows Server 2016 OpenOffice"
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp RecreateServerImage --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
