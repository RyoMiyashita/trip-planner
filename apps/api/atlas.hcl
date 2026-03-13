env "local" {
  src = "file://schema.sql"
  dev = "docker://mysql/8/trip_planner"
  migration {
    dir = "file://migrations"
  }
  format {
    migrate {
      diff = "{{ sql . \"  \" }}"
    }
  }
}
