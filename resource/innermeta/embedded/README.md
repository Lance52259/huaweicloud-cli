# embedded 内嵌元数据

本目录存放CLI工具支持云服务相关命令所需的元数据，编译时通过 `//go:embed embedded` 内嵌进二进制包。

## 目录结构

```
embedded/
└─ services/
   ├─ services_operations.json                 # 云服务Operations索引文件
   └─ <SVC>/                                   # 云服务目录
      ├─ <operationId>[_<version>].json        # Operation对应的JSON详情中文文件（多版本Operation有版本后缀）
      ├─ <operationId>[_<version>]_en.json     # Operation对应的JSON详情英文文件（单版本Operation无版本后缀）
      └─ errors.json                           # 错误码JSON文件
```