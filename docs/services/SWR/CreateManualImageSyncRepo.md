# CreateManualImageSyncRepo

对于镜像仓库已有的镜像，如果想在其他区域使用，需要手动触发镜像同步。 判断是否同步成功的方法如下：响应状态码为200，无报错信息，表示同步成功。通过SWR管理控制台或调用查询镜像仓库概要信息接口，在目标区域的目标组织下，若存在所同步的镜像版本表示同步成功。

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`POST /v2/manage/namespaces/{{namespace}}/repos/{{repository}}/sync_images`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --namespace
    required    string    path    组织名称。小写字母开头，后面跟小写字母、数字、小数点、下划线或中划线（其中下划线最多允许连续两个，小数点、下划线、中划线不能直接相连），小写字母或数字结尾，1-64个字符。
  --repository
    required    string    path    镜像仓库名称
  --imageTag.[N]
    required    array<string>    body    版本
  --remoteNamespace
    required    string    body    目标组织
  --remoteRegionId
    required    string    body    目标region ID。
  --override
    optional    boolean    body    是否覆盖，默认为false
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SWR CreateManualImageSyncRepo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR CreateManualImageSyncRepo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "imageTag": [
      {}
    ],
    "override": true,
    "remoteNamespace": "string",
    "remoteRegionId": "string"
  },
  "path": {
    "namespace": "value",
    "repository": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SWR CreateManualImageSyncRepo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N]
    array<string>    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
