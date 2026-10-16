# IMS (IMS) Error Codes

This file is the model error code table for all operations of the service IMS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| IMG.0001 |  | The request message format is invalid. | Use the correct format. |
| IMG.0002 |  | The image name contains more than 128 characters. | Reduce the length of the image name. |
| IMG.0003 |  | The image name format is invalid. | Check whether the image name is valid. |
| IMG.0004 |  | The image name contains more than 1024 characters. | Reduce the length of the image description to within 1024 characters. |
| IMG.0005 |  | The ECS does not exist. | Check whether the ECS exists. |
| IMG.0006 |  | The system disk of the ECS cannot be used to create an image. | Check the system disk status of the ECS. |
| IMG.0007 |  | The message body is empty. | Check whether the message body is valid. |
| IMG.0008 |  | The ECS cannot be used to create an image because it is not in the Stopped state. | Stop the ECS and try again. |
| IMG.0009 |  | The image name already exists. | Change another image name. |
| IMG.0010 |  | The ECS cannot be used to create an image because it has in-progress tasks. | Try again after the tasks are complete. |
| IMG.0011 |  | forceCreate must be set to true. | Set forceCreate to true. |
| IMG.0012 |  | The ECS ID is invalid. | Enter a valid ECS ID. |
| IMG.0013 |  | The image name is not specified. | Enter a valid image name. |
| IMG.0014 |  | An exception occurred when IaaS OpenStack was executing the task. | Contact technical support. |
| IMG.0015 |  | The number of private images has reached the quota. | Increase the quota or delete existing images. |
| IMG.0016 |  | An error occurred when the request body was deleted. | Contact technical support. |
| IMG.0017 |  | The URL format is incorrect. | Check whether the URL format is valid. |
| IMG.0018 |  | An error occurred when the job was submitted. | Contact technical support. |
| IMG.0019 |  | The backup ID is not specified. | Check whether the current backup ID is valid. |
| IMG.0020 |  | The backup does not exist. | Check whether the backup file exists. |
| IMG.0021 |  | The source type is unknown. | Select a correct source type. |
| IMG.0022 |  | A disk in the current state cannot be used to create images. | Check the disk status. |
| IMG.0023 |  | An exception occurred during job query. | Contact technical support. |
| IMG.0024 |  | The image type in the request is incorrect. | Select either BMS or ECS. |
| IMG.0025 |  | The user type in the request is incorrect. | Check whether the user type is valid. |
| IMG.0026 |  | You do not have the rights to perform the operation. | Contact technical support. |
| IMG.0027 |  | The image ID in the request does not exist. | Use a valid image ID. |
| IMG.0028 |  | The image in the request is protected. | Contact technical support. |
| IMG.0029 |  | The backup in the request has already been used to create an image. | Select another backup that has not been used. |
| IMG.0030 |  | The project ID and token in the request are invalid. | Enter a correct project ID and token. |
| IMG.0031 |  | The resource ID in the request is incorrect. | Use a valid image ID. |
| IMG.0032 |  | The backup is unavailable. | Check whether the backup is available. |
| IMG.0033 |  | The backup is not a system disk backup. | Check whether the backup is a system disk backup. |
| IMG.0034 |  | The number of images cannot be modified. | Contact technical support. |
| IMG.0035 |  | An attribute conflict occurred during the modification. | Contact technical support. |
| IMG.0036 |  | An error occurred when the value of asumeToken was obtained. | Contact technical support. |
| IMG.0037 |  | An error occurred in the AK/SK was obtained. | Contact technical support. |
| IMG.0038 |  | An error occurred when the bucket was created. | Contact technical support. |
| IMG.0039 |  | An error occurred when read and write permissions of the bucket were granted to a specified user. | Contact technical support. |
| IMG.0040 |  | An error occurred in the object storage address was obtained. | Contact technical support. |
| IMG.0041 |  | The authorized account is empty. | Use a valid account. |
| IMG.0042 |  | The image is not a marketplace image. | Check the operations that can be performed on the image. |
| IMG.0043 |  | The image has already been published in the Marketplace by others. | Use a compliant image file. |
| IMG.0044 |  | The image is not the one being published in the Marketplace. | Check whether the image has been published in the Marketplace. |
| IMG.0045 |  | Failed to generate the image product code. | Contact technical support. |
| IMG.0046 |  | The image is unavailable. | Check the image status. |
| IMG.0047 |  | This operation can be performed only by the image owner. | Check whether you have the permission to operate the image. |
| IMG.0048 |  | The operation on the marketplace image is unknown. | Perform a correct operation. |
| IMG.0049 |  | The image has been published in the Marketplace or is being published to Marketplace. | Do not release the image repeatedly. |
| IMG.0050 |  | Image release to Marketplace cannot be set to Failed. | Check the operations supported by the image. |
| IMG.0051 |  | An image created using a CSBS backup cannot be published in the Marketplace. | Select an image that can be published. |
| IMG.0052 |  | A shared image cannot be published in the Marketplace. | Select an image that can be published. |
| IMG.0053 |  | An error occurred when the domain information of the shadow account was obtained. | Contact technical support. |
| IMG.0054 |  | The image description format is invalid. | Check the image description. It can contain no more than 1024 characters that consist of only letters and digits. Spaces and angle brackets (< >) are not allowed. |
| IMG.0055 |  | The memory or disk size is invalid. | Check the memory (MB) or disk size (GB) supported by the image. |
| IMG.0056 |  | The OS version is invalid. | Select the correct os version. |
| IMG.0057 |  | The image file does not exist, is empty, or in the incorrect format. | Select a valid image file. |
| IMG.0058 |  | The region of the bucket where the image file is stored is inconsistent with that of the user. | Ensure that the bucket where the image is stored is in region as the user. |
| IMG.0059 |  | The size of the image file exceeds the maximum allowed. | Check whether the size of the image file is less than or equal to 128 GB. |
| IMG.0060 |  | The number of tasks exceeds the flow control limit. | Wait for a while and then try again. |
| IMG.0061 |  | Unknown system error. | Contact technical support. |
| IMG.0062 |  | The image name is incorrect. | Check whether the image name is valid. |
| IMG.0063 |  | The ECS type does not support image creation. | Select an ECS that supports image creation. |
| IMG.0064 |  | Failed to obtain tenant information from IAM. | Contact technical support. |
| IMG.0065 |  | Failed to obtain the tenant domain from IAM. | Contact technical support. |
| IMG.0066 |  | The image ID is incorrect. | Enter a correct image ID. |
| IMG.0067 |  | The project ID is incorrect. | Enter a correct project ID. |
| IMG.0068 |  | The specified bucket name is empty. | Check whether the specified bucket name is empty and enter a correct bucket name. |
| IMG.0069 |  | The specified bucket cannot be accessed. | Contact technical support. |
| IMG.0070 |  | The image file already exists. | Check whether the file exists in the corresponding directory of the OBS bucket or in the OBS bucket. |
| IMG.0071 |  | The image cannot be exported. | Select another image. |
| IMG.0072 |  | The specified image format is not supported. | Check the image format. Only VHD, RAW, ZVHD, and QCOW2 are supported. The default format is VHD. |
| IMG.0073 |  | The name of the exported file is empty. | Enter a correct file name. |
| IMG.0074 |  | The file name length exceeds the limit. | Reduce the length of the file name. |
| IMG.0075 |  | The file name contains invalid characters. | Ensure that the image file name meets the following requirements:
The name cannot start or end with space.
The name contains 1 to 128 characters.
The name contains the following four types of characters:
Uppercase letters
Lowercase letters
Digits
Special characters, including hyphens (-), periods (.), underscores (_), and space |
| IMG.0076 |  | You cannot share an image with yourself. | Do not share images with yourself. |
| IMG.0077 |  | The public image cannot be exported. | Select another image. |
| IMG.0078 |  | A marketplace image or private image created from a marketplace image cannot be exported. | Select another image. |
| IMG.0079 |  | A system disk image created from a charged image cannot be exported. | Select another image. |
| IMG.0080 |  | The image created from a CSBS backup cannot be exported. | Export the image after the backup is created. |
| IMG.0081 |  | The image cannot be exported because it is created from an image file. | Select another image. |
| IMG.0082 |  | The image cannot be published in the Marketplace. | Check whether the image can be published. |
| IMG.0083 |  | The image is a public image. | - |
| IMG.0084 |  | The image is a private image. | - |
| IMG.0085 |  | The publishing mode is incorrect. | - |
| IMG.0086 |  | No image was found. | Check whether the image exists. |
| IMG.0087 |  | The token is incorrect. | Enter a correct token. |
| IMG.0088 |  | The number of shared images has reached the quota. | Increase the quota. |
| IMG.0089 |  | A public image or marketplace image cannot be shared. | Check the constraints of image sharing. |
| IMG.0090 |  | An image being created cannot be deleted. | Delete the image after the image is created. |
| IMG.0091 |  | A protected image cannot be deleted. | Remove the image from Marketplace. |
| IMG.0092 |  | The image can only be deleted by the owner. | Ask the image owner to delete the image. |
| IMG.0093 |  | A marketplace image cannot be deleted. | Do not delete marketplace images. |
| IMG.0094 |  | The public image cannot be deleted. | Do not delete public images. |
| IMG.0095 |  | The key does not exist. | Check whether the key exists. |
| IMG.0096 |  | The specified KMS key ID must be different from the image key ID. | Check whether the specified KMS key ID is the same as the image key ID. |
| IMG.0097 |  | The key is not enabled. | Enable the key. |
| IMG.0098 |  | The encrypted image cannot be shared or published in the Marketplace. | Copy the image to a non-encrypted image and then share or release the non-encrypted image. |
| IMG.0099 |  | You do not have the permission to access the key. | Check whether you have the permission to access the key. |
| IMG.0100 |  | You do not have OBT permission for KMS. | Check whether you have the OBT permission for KMS. |
| IMG.0101 |  | The original key does not exist. | Check whether the key is valid. |
| IMG.0102 |  | The original key is not enabled. | Enable the original key. |
| IMG.0103 |  | You do not have the permission to access the original key. | Check whether you have the permission to access the key. |
| IMG.0104 |  | Enter the project name if there are multiple projects in the same region. | Enter the project name. |
| IMG.0105 |  | The operation is not supported. | Contact technical support. |
| IMG.0106 |  | The image owner is another tenant. | Confirm the image owner. |
| IMG.0107 |  | A marketplace image cannot be shared. | Check the constraints of image sharing. |
| IMG.0108 |  | The tenant ID was not found in the current region. | Contact technical support. |
| IMG.0109 |  | The bucket name contains invalid characters. | Check whether the bucket name is valid. |
| IMG.0110 |  | The system disk is unavailable and cannot be used to create images. | Create an image when the system disk is available. |
| IMG.0111 |  | The size of the system disk exceeds the maximum allowed. | Ensure that the ECS system disk size is greater than or equal to the system disk size of the image and smaller than 1024 GB. |
| IMG.0112 |  | Failed to add the tenant. | Contact technical support. |
| IMG.0113 |  | Failed to delete the tenant. | Contact technical support. |
| IMG.0114 |  | Failed to query the tenant details. | Contact technical support. |
| IMG.0115 |  | The image tag is invalid. | Check the validity of the image tag. |
| IMG.0116 |  | The number of image tags exceeds the quota. | Delete tags that are unnecessary or not in use. |
| IMG.0117 |  | The image type can only be BMS or ECS. | Select a BMS or ECS as the image source. |
| IMG.0118 |  | The BMS image does not support KMS encryption. | Modify the BMS image configuration. |
| IMG.0119 |  | The ECS does not have a system disk. | Attach a system disk to the ECS. |
| IMG.0120 |  | The specified data disk ID is unavailable. | Check whether the current data disk ID is valid. |
| IMG.0121 |  | The object cannot be found. | Check whether the object exists. |
| IMG.0122 |  | The OS type is invalid. | Select an OS supported by IMS. |
| IMG.0123 |  | The image file address in the request is duplicate. | Delete the duplicate image file address. |
| IMG.0124 |  | The data disk image cannot be published in the Marketplace. | Select another image. |
| IMG.0125 |  | The data disk image cannot be published as a public image. | Check the constraints on data disk images. |
| IMG.0126 |  | The ECS in the current status cannot be used to create a full-ECS image. | Check the ECS status. Ensure that the ECS is in the Running or Stopped state. |
| IMG.0127 |  | The CSBS backup does not exist. | Check whether the CSBS backup exists. |
| IMG.0128 |  | A full-ECS image cannot be exported. | Check the constraints on image export. |
| IMG.0129 |  | A full-ECS image cannot be published in the Marketplace. | Select another image. |
| IMG.0130 |  | A full-ECS image cannot be exported or replicated. | Check the constraints on full-ECS images. |
| IMG.0131 |  | A full-ECS image cannot be published in the Marketplace. | Check the constraints on full-ECS images. |
| IMG.0132 |  | A CSBS backup in the current state cannot be used to create a full-ECS image. | Wait until the CSBS backup becomes available. |
| IMG.0133 |  | You are not allowed to access the CSBS backup. | Apply for the permissions. |
| IMG.0134 |  | The CSBS backup has been registered as an image. | A CSBS backup can be used to create only one full-ECS image. Select another CSBS backup. |
| IMG.0135 |  | A full-ECS image cannot be shared. | Check the constraints of image sharing. |
| IMG.0136 |  | Failed to create a full-ECS image because a backup is being created for the ECS. | Wait until the CSBS backup or CBR backup becomes available. |
| IMG.0137 |  | Failed to obtain the ECS information. | Check whether the ECS ID is correct and whether you have the permission to perform operations on the ECS. |
| IMG.0138 |  | Failed to obtain the OS type information. | Contact technical support. |
| IMG.0139 |  | Other disks on the ECS are being used to create ECSs. | Contact technical support. |
| IMG.0140 |  | The disks in the request are from different ECSs. | Ensure that the ECS to which the disks are attached is the same. |
| IMG.0141 |  | The value of hw_firmware_type is not uefi or bios. | Set hw_firmware_type to uefi or bios. |
| IMG.0142 |  | Replication must be performed across regions. | Select another destination region. |
| IMG.0143 |  | An encrypted image cannot be replicated cross regions. | Select an unencrypted image. |
| IMG.0144 |  | The image does not exist. | Check whether the image exists. |
| IMG.0145 |  | The project name is incorrect. | Enter a correct project name. |
| IMG.0146 |  | The size of the image to be replicated across regions exceeds the upper limit. | Check whether the image size is less than or equal to 128 GB. |
| IMG.0147 |  | The entered region information is incorrect. | Enter the correct region information. |
| IMG.0148 |  | The image is being exported. | Wait until the image is exported. |
| IMG.0149 |  | The number of image replicated cross regions exceeds the maximum number allowed at a time. | Try again later. |
| IMG.0150 |  | The CSBS backup used to create the full-ECS image already exists in the destination region, and the full-ECS image cannot be replicated again. | Do not copy the full-ECS again. |
| IMG.0151 |  | The agency does not have the permissions to perform this operation on the target project. | Create an agency again. The agency must have the IMS Administrator permission in both the source and destination regions. |
| IMG.0152 |  | A full-ECS image is available only in the specified AZ. | Contact technical support. |
| IMG.0153 |  | DESS or DSS disks cannot be used to create images. | Select another ECS. |
| IMG.0154 |  | Failed to communicate with EPS. | Contact technical support. |
| IMG.0155 |  | Failed to check the enterprise project ID validity. | Contact technical support. |
| IMG.0156 |  | Failed to associate the image with the enterprise project ID. | Contact technical support. |
| IMG.0157 |  | Incorrect image type. | Select a correct image type. |
| IMG.0158 |  | Only image files in RAW or ZVHD2 format support the fast image creation function. For RAW image files, bitmap files must be uploaded to the OBS bucket together with image files. | Check the image file format. If a RAW image file is used, provide the bitmap file. |
| IMG.0159 |  | os_version is required when image files are used to create ECSs through the fast image creation function. | Enter the OS version. |
| IMG.0160 |  | Only images smaller than 128 GB can be exported. | Images larger than 128 GB cannot be exported. |
| IMG.0161 |  | You do not have permission. | Contact technical support. |
| IMG.0162 |  | The value contains a maximum of 12 characters that consist of letters and spaces, and cannot start or end with a space | Please check whether the name named by the manufacturer is legal. |
| IMG.0163 |  | This image cannot be titled by vendors. Only images running a Windows OS booted in BIOS mode can be titled by vendors. | Contact technical support. |
| IMG.0164 |  | Failed to create an image because the spot ECS is being reclaimed. | Failed to create an image because the spot ECS is being reclaimed. |
| IMG.0165 |  | You do not have permission to access the CSBS backup. | Contact technical support. |
| IMG.0166 |  | OS version information must be contained when an ISO file is used to create an image. | OS version information must be contained when an ISO file is used to create an image. |
| IMG.0167 |  | The ISO image does not support this function. | Contact technical support. |
| IMG.0168 |  | Data disk images cannot be updated. | Contact technical support. |
| IMG.0169 |  | Failed to update the image because the OS versions are different. | Contact technical support. |
| IMG.0170 |  | Failed to update the image because the image formats are different. | Contact technical support. |
| IMG.0171 |  | Failed to update the image because the minimum disk space is less than that of the source image. | Contact technical support. |
| IMG.0172 |  | Failed to update the image because the minimum memory is less than that of the source image. | Contact technical support. |
| IMG.0173 |  | Failed to update the image because the image environment types are different. | Contact technical support. |
| IMG.0174 |  | Failed to update the image because the name of the source image is different from that of the target image. | Contact technical support. |
| IMG.0175 |  | The folder name and image file name cannot contain spaces. | Check whether the file name is valid. |
| IMG.0176 |  | Failed to delete the full-ECS backup. | Contact technical support. |
| IMG.0177 |  | The source and target tenants reside in different regions. | Check whether the source and target tenants reside in the same region. |
| IMG.0178 |  | The target tenant is the same as the source tenant. | The target tenant cannot be the same as the source tenant. Please check. |
| IMG.0179 |  | The token of the source image agency is invalid. | Contact technical support. |
| IMG.0180 |  | CBR does not support full-ECS image creation. | Contact technical support. |
| IMG.0181 |  | Failed to obtain ECSs that can be protected. | Contact technical support. |
| IMG.0182 |  | Insufficient vault capacity. Please expand the capacity. | Check whether the vault capacity is sufficient. |
| IMG.0183 |  | The ECS can only be associated with one vault. | Ensure that the resource is not associated with any other vault. |
| IMG.0184 |  | Failed to obtain the vault. | Check whether the vault exists. |
| IMG.0185 |  | The number of ECSs associated with the vault has reached the upper limit. | Create another vault or delete unused resources. |
| IMG.0186 |  | The ECS is associated with the CSBS service. | Contact technical support. |
| IMG.0187 |  | KMS access traffic has reached the upper limit. | Contact technical support. |
| IMG.0188 |  | Vault is unavailable. | Contact technical support. |
| IMG.0189 |  | The target CSBS vault does not support image replication. | Contact technical support. |
| IMG.0190 |  | Full-ECS images can be created only from CBR backups. | Contact technical support. |
| IMG.0191 |  | Failed to query ECS flavors. | Contact technical support. |
| IMG.0192 |  | The flavor used to query images is invalid. | Contact technical support. |
| IMG.0193 |  | The vault is not a CBR backup vault. | Check that the vault is a CBR backup vault. |
| IMG.0194 |  | The maximum number of images that can be imported at one time has been reached. | Contact technical support. |
| IMG.0195 |  | Full-ECS images created from CBR backups must contain the OS version. | Specify the OS version. |
| IMG.0196 |  | The image cannot be replicated because it is not accepted by the recipient. | Accept the shared image. |
| IMG.0197 |  | Failed to replicate the shared image because it is encrypted using KMS. | Shared encrypted images cannot be replicated. |
| IMG.0198 |  | Backup ID does not match the backup type or the backup does not exist. | Check whether the backup ID matches the backup type. |
| IMG.0212 |  | The value of architecture is not x86 or arm. | Please set the value of the architecture parameter to x86 or arm. |
| IMG.0238 |  | Not real-name authentication. | Please perform real-name authentication. |
| IMG.0239 |  | Insufficient balance. | Please check balance. |
| IMG.0241 |  | Incomplete payment information. | Please complete the payment information. |
| IMG.0242 |  | Insufficient budget of enterprise department. | Please supplement enterprise department budget. |
| IMG.0251 |  | License must be BYOL or system license. | Set License Type to BYOL or Platform. |
| IMG.0252 |  | License type not supported by OS. | Change the OS or contact technical support. |
| IMG.0253 |  | System licenses not supported by OS. | Set License Type to BYOL. |
| IMG.1090 |  | License must be BYOL or system license. | Set License Type to BYOL or Platform. |
| IMG.1091 |  | License type not supported by image file OS. | Change the OS or contact technical support. |
| IMG.1092 |  | System licenses not supported by image file OS. | Set License Type to BYOL. |
| IMG.1075 |  | Failed to register the image file. | Contact technical support. |
| IMG.1054 |  | The obs role is invalid. | Contact technical support. |
| IMG.1083 |  | The image can not be shared. | Contact technical support. |
| IMG.1084 |  | Update image member status failed. | Contact technical support. |

