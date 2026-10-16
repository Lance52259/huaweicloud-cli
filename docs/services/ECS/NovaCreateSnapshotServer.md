# NovaCreateSnapshotServer

用弹性云服务器创建一个镜像，后续可以使用该镜像创建弹性云服务器。

对于弹性云服务器创建的镜像，会以快照的形式放在存储节点。

> 说明：
> 
> 该接口为社区原生接口，不适用公有云平台上创建镜像。
> 
> - 如需创建系统盘镜像或数据盘镜像，请使用IMS接口：POST /v2/cloudimages/action，使用指导请参见《[镜像服务API参考](https://support.huaweicloud.com/api-ims/zh-cn_topic_0121588329.html)》的“制作镜像”章节。
> - 如需创建整机镜像，请使用IMS接口：POST /v1/cloudimages/wholeimages/action，使用指导请参见《[镜像服务API参考](https://support.huaweicloud.com/api-ims/zh-cn_topic_0121588329.html)》的“制作整机镜像”章节。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST 06 /v2.1/{{project_id}}/servers/{{server_id}}/action`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --OpenStack-API-Version
    optional    string    header    微版本头
  --server_id
    required    string    path    云服务器ID。
  --createImage.name
    required    string    body    镜像名称，长度大于0小于243字节
  --createImage.metadata.{*}
    optional    string    body    镜像属性，属性名称的长度大于0小于255字节
```

## 请求示例

1. 执行 `hcloud ECS NovaCreateSnapshotServer --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS NovaCreateSnapshotServer --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "createImage": {
      "metadata": {
        "{*}": "value"
      },
      "name": "value"
    }
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

```bash
hcloud ECS NovaCreateSnapshotServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  image_id
    string    镜像UUID
    
    在微版本2.45微版本中支持
  Location
    string    镜像的本地url，在请求头中返回。
    
    在微版本2.44后不支持。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "image_id": "ee10f19c-503c-44af-af2f-73d5e42f7a17"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
