-- =================================================
--                    Data we add
-- =================================================
CREATE NEW TABLE Languages(
    Id int unsigned,
    Name varchar(50)
);
-- Like container, .zip, executable
CREATE NEW TABLE PackageTypes(
    Id int unsigned,
    Name varchar(50),
    LangId int unsigned,
    FOREIGN KEY(LangId) REFERENCES Languages(Id)
);
CREATE NEW TABLE OsType(
    Id int unsigned,
    Name varchar(50)
);

-- All configs a client can have.
-- Something like backup, show health, auto update or other stuff
CREATE NEW TABLE PossibleClientConfigs(
    Id int unsigned,
    Name varchar(100),
    Description varchar(250),
    LangId int unsigned,
    FOREIGN KEY(LangId) REFERENCES Languages(Id)
);

-- All apps that are supported
CREATE NEW TABLE Apps(
    Id int unsigned NOT NULL,
    AppName varchar(150) NOT NULL,
    Description varchar(250),
    Version varchar(100),
    LangId int unsigned NOT NULL,

    FOREIGN KEY(LangId) REFERENCES Languages(Id)
);

-- All Config stuff a app needs
CREATE NEW TABLE AppConfig(
    Id int unsigned NOT NULL,
    ConfigName varchar(100),
    Description varchar(250),
    Required boolean,
    PackagePath varchar(200),

    PackageType int unsigned NOT NULL,
    LangId int unsigned NOT NULL,
    AppId int unsigned NOT NULL,

    FOREIGN KEY(PackageType) REFERENCES PackageTypes(Id),
    FOREIGN KEY(LangId) REFERENCES Languages(Id),
    FOREIGN KEY(AppId) REFERENCES Apps(Id)
);


INSERT INTO Languages() VALUES
    (1, "Deutsch"),
    (2, "English"),
    (3, "Svenska");

INSERT INTO PackageTypes() VALUES
    (1, "Docker container", 1),
    (2, "Zip Ordner", 1),
    (3, "Tar Ordner", 1),
    (4, "Ausführbares Programm", 1),
    (1, "Docker container", 2),
    (2, "Zip folder", 2),
    (3, "Tar folder", 2),
    (4, "Executable", 2),
    (1, "Docker container", 3),
    (2, "Zip Mapp", 3),
    (3, "Tar Mapp", 3),
    (4, "Körbart program", 3);

INSERT INTO OsType() VALUES
    (1, "Linux"),
    (2, "Unix-like"),
    (3, "Windows");

INSERT INTO Apps VALUES
    (1, "I'am a todo", "TODO", "1234", 1);

INSERT INTO AppConfig() VALUES
    (1, "TODO", "TODO", 0, "TODO", 2, 1, 1);


-- TODO (MK): add other languages here!
INSERT INTO PossibleClientConfigs VALUES
    (1, "Auto-Update", "Ermöglicht Automatische Updates. Diese betreffen das Betriebssystem, sowie die Apps der VM", 1),
    (2, "Backup", "Ausgewählte Pfade werden gesichert", 1),
    (3, "Überwachung", "Überwachung der VM ermöglichen", 1),m
    (1, "Auto-Update", "Allows the client to update the operating system and all the software on the VM.", 2),
    (2, "Backup", "Allows the client to make Backup's for the selected data.", 2),
    (3, "Monitor", "Allows the client to collect data for monitoring purposes.", 2);


-- =================================================
--                Data the user adds
-- =================================================

CREATE NEW TABLE User(
    Id int unsigned AUTO_INCREMENT PRIMARY KEY,
    UserName varchar(255) NOT NULL,
    PwHash varchar(255) NOT NULL,
    Email varchar(255)
);

-- TODO (MK): Maybe add Permissions at somepoint?

-- Maybe we will add this in the future
-- Just for grouping everything better together
CREATE NEW TABLE Project(
    Id int unsigned AUTO_INCREMENT PRIMARY KEY
);

-- Those clients sit inside a vm and communicate with us
CREATE NEW TABLE Client(
    Id UUID AUTO_INCREMENT PRIMARY KEY,
    HostName varchar(200) NOT NULL,
    IpAddress varchar(50) NOT NULL,
    OsType int unsigned NOT NULL,

    FOREIGN KEY(OsType) REFERENCES OsType(Id);
);

-- All configs a client has
CREATE NEW TABLE ClientConfig();

-- All apps a client has to install
CREATE NEW TABLE ClientApps();

-- All certificate stuff for clients.
-- Every client needs to have a cert, for doing stuff
CREATE NEW TABLE ClientCertReference(
    Id int unsigned AUTO_INCREMENT PRIMARY KEY,
    CertLocation varchar(100) NOT NULL,
    CertSerialNum varchar(100) NOT NULL,
    ClientId UUID NOT NULL,

    FOREIGN KEY(ClientId) REFERENCES Client(Id)
);



-- All locations a user has added:
CREATE NEW TABLE BackupLocations();

-- All configs a user has added:
CREATE NEW TABLE BackupConfig();


-- TODO (MK): Add more tables about VM config stuff
--  - Save the user theyre and the init PW
--  - Save general configs
--  - Host Types: so we know what client to use and which version (Proxmox v6, v7; Kubernetes)
