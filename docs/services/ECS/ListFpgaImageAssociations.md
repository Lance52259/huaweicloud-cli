# ListFpgaImageAssociations

本接口用于查询租户可见的FPGA镜像与弹性云服务器镜像之间的关联映射关系列表。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/cloudservers/fpga_image/associations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fpga_image_id
    optional    string    query    FPGA镜像ID。
    
    > 说明
    > 
    > 只有至少指定fpga_image_id和image_id参数中的一个时，用户才可能查询到关联关系，否则只会返回一个空列表。
  --image_id
    optional    string    query    ECS镜像ID。
    
    > 说明
    > 
    > 只有至少指定fpga_image_id和image_id参数中的一个时，用户才可能查询到关联关系，否则只会返回一个空列表。
  --page
    optional    integer    query    分页查询的页数。
    
    该参数值需满足如下要求：
    
    - 十进制整数
    
    - 取值范围[1, 65535)
    
    - 不能包含“+”
    
    > 说明
    > 
    > page和size的参数值均存在时，分页查询功能才会生效。如果只存在一个，系统会显示参数非法的错误。当同时指定image_id和fpga_image_id参数时，page和size参数指定的分页查询功能将不生效。
  --size
    optional    integer    query    分页查询时，每页最多展示的记录数。
    
    - 十进制整数。
    
    - 取值范围[1, 100]。
    
    - 不能包含“+”
    
    > 说明
    > 
    > page和size的参数值均存在时，分页查询功能才会生效。如果只存在一个，系统会显示参数非法的错误。当同时指定image_id和fpga_image_id参数时，page和size参数指定的分页查询功能将不生效。
```

## 请求示例

1. 执行 `hcloud ECS ListFpgaImageAssociations --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS ListFpgaImageAssociations --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "fpga_image_id": "value",
    "image_id": "value",
    "page": 1,
    "size": 1
  }
}
```

```bash
hcloud ECS ListFpgaImageAssociations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  associations.[N].image_id
    string    弹性云服务器镜像ID。
  associations.[N].fpgaimages.[N].id
    string    FPGA镜像的ID。
  associations.[N].fpgaimages.[N].name
    string    FPGA镜像的名称。
  associations.[N].fpgaimages.[N].description
    string    FPGA镜像的描述信息。
  associations.[N].fpgaimages.[N].status
    string    FPGA镜像状态。取值如下：
    
    - initialling：表示创建FPGA镜像任务初始化中。
    
    - scheduling：表示FPGA镜像等待调度创建。
    
    - creating：表示FPGA镜像正在创建中。
    
    - saving：表示FPGA镜像正在上传文件到后端存储。
    
    - deleting：表示FPGA镜像正在删除中。
    
    - error：表示FPGA镜像创建失败。
    
    - active：表示FPGA镜像可以正常使用。
  associations.[N].fpgaimages.[N].size
    integer    FPGA镜像的文件大小，单位为MB。
  associations.[N].fpgaimages.[N].createdAt
    string    FPGA镜像的创建时间。
    
    使用UTC（Coordinated Universal Time）时间。
  associations.[N].fpgaimages.[N].protected
    boolean    该FPGA镜像是否受保护。
    
    受保护是指，该FPGA镜像与创建弹性云服务器使用的镜像关联，此时，不可以执行删除FPGA镜像的操作。
  associations.[N].fpgaimages.[N].message
    string    FPGA镜像的附加信息。
  associations.[N].fpgaimages.[N].metadata.{*}
    string    FPGA镜像的元数据信息。
  associations.[N].fpgaimages.[N].log_directory
    string    FPGA镜像的构建日志文件在OBS中的目录路径，格式为“桶名:目录路径”，例如“obs-fpga:vu9p/log”。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "associations": [
    {
      "fpgaimages": [
        {
          "createdAt": "2017-10-16 07:46:06",
          "description": "relate-test",
          "id": "4010a32b5f231f04015f24259efd0429",
          "log_directory": "obs-fpga:vu9p/log",
          "message": null,
          "metadata": {
            "shell_type": "OCL",
            "shell_version": "1.0"
          },
          "name": "relate-test",
          "protected": true,
          "size": 40,
          "status": "active"
        },
        {
          "createdAt": "2017-10-16 06:48:21",
          "description": "desc123",
          "id": "4010a32b5f231f04015f23f0c07c041a",
          "log_directory": "obs-fpga:vu9p/log",
          "message": null,
          "metadata": {
            "shell_type": "OCL",
            "shell_version": "1.0"
          },
          "name": "name123",
          "protected": true,
          "size": 60,
          "status": "active"
        }
      ],
      "image_id": "89e38a0a-de83-4f3d-83b9-a2df2c605487"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
