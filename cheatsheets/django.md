# Django Commands Cheatsheet

## Project Management
```bash
django-admin startproject myproject   # Create a new project
python manage.py runserver            # Start development server
python manage.py startapp myapp       # Create a new app
python manage.py shell                # Open Django shell
python manage.py check                # Check for errors
```

## Database
```bash
python manage.py makemigrations       # Create migrations
python manage.py migrate              # Apply migrations
python manage.py sqlmigrate <app> <migration>  # Show SQL for migration
python manage.py showmigrations       # List migrations
```

## Users & Auth
```bash
python manage.py createsuperuser      # Create admin user
python manage.py changepassword <user> # Change password
```

## Testing
```bash
python manage.py test                 # Run tests
```

## Static Files
```bash
python manage.py collectstatic        # Collect static files
```

## Internationalization
```bash
django-admin makemessages -l <lang>   # Extract translatable strings
django-admin compilemessages          # Compile translations
```

## Admin Management
- Add app to `INSTALLED_APPS`
- Register models in `admin.py`
